// Package app orquestra os casos de uso de conta: entrar, renovar a sessão e editar o perfil.
package app

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"bora/services/api/internal/modules/identity/internal/domain"
	"bora/services/api/internal/platform/authn"
)

// Limites de segurança (RNF-03).
const (
	OTPTTL          = 10 * time.Minute
	OTPMaxAttempts  = 5
	OTPPerEmailHour = 5
	OTPResendAfter  = 30 * time.Second
	AnonPerIPHour   = 60
	RefreshTTL      = 30 * 24 * time.Hour
	AccessTTL       = 15 * time.Minute
	// refreshGrace aceita de novo o token recém-trocado: cobre a resposta que se perdeu
	// na rede. Depois disso, reuso é sinal de roubo e derruba a sessão.
	refreshGrace = 30 * time.Second
)

// Erros que a camada HTTP traduz.
var (
	ErrUserNotFound        = errors.New("conta não encontrada")
	ErrOTPExpired          = errors.New("código vencido ou já usado")
	ErrOTPWrong            = errors.New("código incorreto")
	ErrSession             = errors.New("sessão inválida")
	ErrIDToken             = errors.New("ID token inválido")
	ErrProviderUnavailable = errors.New("provedor de login indisponível")
)

// RateLimitError diz quanto falta para poder tentar de novo.
type RateLimitError struct{ RetryAfter time.Duration }

func (e RateLimitError) Error() string { return "muitas tentativas" }

// Users guarda contas e publica os eventos na mesma transação.
type Users interface {
	CreateAnonymous(ctx context.Context) (domain.User, error)
	ByID(ctx context.Context, id string) (domain.User, error)
	// SignIn encontra ou cria a conta e une a anônima, se houver (P-07).
	SignIn(ctx context.Context, id domain.ExternalIdentity, anonymousID string) (domain.User, error)
	UpdateProfile(ctx context.Context, id string, name *string, interests []string) (domain.User, error)
	// Delete apaga a conta e avisa os outros módulos, que apagam os dados que guardam dela.
	Delete(ctx context.Context, id string) error
	PublishOTP(ctx context.Context, email, code, locale string, expiresAt time.Time) error
}

// Session é o que fica guardado por sessão de refresh.
type Session struct {
	UserID    string
	Anonymous bool
}

// Ephemeral guarda o que expira: códigos, sessões e limites.
type Ephemeral interface {
	SaveOTP(ctx context.Context, email, hash string, ttl time.Duration) error
	// CheckOTP gasta uma tentativa; acertar apaga o código.
	CheckOTP(ctx context.Context, email, hash string, maxAttempts int) error
	// Hit conta um uso e devolve RateLimitError quando passa do limite.
	Hit(ctx context.Context, key string, limit int, window time.Duration) error
	CreateSession(ctx context.Context, id, hash string, s Session, ttl time.Duration) error
	RotateSession(ctx context.Context, id, oldHash, newHash string, grace, ttl time.Duration) (Session, error)
	DeleteSession(ctx context.Context, id, hash string) error
	RevokeSession(ctx context.Context, id string) error
}

// AccessTokens emite o token de acesso curto.
type AccessTokens interface {
	IssueAccess(p authn.Principal, ttl time.Duration) (string, error)
}

// IDTokens confere o ID token de um provedor (Google ou Apple).
type IDTokens interface {
	Verify(ctx context.Context, idToken string) (domain.ExternalIdentity, error)
}

// Tokens é o par devolvido ao app.
type Tokens struct {
	Access    string
	ExpiresIn time.Duration
	Refresh   string
}

// SignedIn é o resultado de entrar.
type SignedIn struct {
	User   domain.User
	Tokens Tokens
}

// Service tem os casos de uso.
type Service struct {
	Users        Users
	Ephemeral    Ephemeral
	Access       AccessTokens
	Providers    map[domain.Provider]IDTokens
	OTPKey       []byte
	OTPPerIPHour int
	// Admins são os e-mails com acesso ao painel, já normalizados.
	Admins map[string]bool
}

// IsAdmin diz se a conta cuida do painel. Todo e-mail de conta já foi provado no login.
func (s *Service) IsAdmin(u domain.User) bool {
	return !u.Anonymous && u.Email != "" && s.Admins[u.Email]
}

// StartAnonymous cria a conta de "Explorar sem conta" (RF-04).
func (s *Service) StartAnonymous(ctx context.Context, ip string) (SignedIn, error) {
	if err := s.Ephemeral.Hit(ctx, "anon:"+ip, AnonPerIPHour, time.Hour); err != nil {
		return SignedIn{}, err
	}
	u, err := s.Users.CreateAnonymous(ctx)
	if err != nil {
		return SignedIn{}, err
	}
	return s.open(ctx, u)
}

// RequestOTP gera o código e pede o envio por evento. Não revela se a conta existe.
func (s *Service) RequestOTP(ctx context.Context, rawEmail, locale, ip string) error {
	email, err := domain.NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	if err := s.Ephemeral.Hit(ctx, "otp:ip:"+ip, s.OTPPerIPHour, time.Hour); err != nil {
		return err
	}
	if err := s.Ephemeral.Hit(ctx, "otp:"+email, OTPPerEmailHour, time.Hour); err != nil {
		return err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n)
	if err := s.Ephemeral.SaveOTP(ctx, email, s.otpHash(email, code), OTPTTL); err != nil {
		return err
	}
	return s.Users.PublishOTP(ctx, email, code, domain.NormalizeLocale(locale), time.Now().Add(OTPTTL))
}

// VerifyOTP confere o código e entra na conta, criando-a se for a primeira vez (RF-01).
func (s *Service) VerifyOTP(ctx context.Context, rawEmail, code, anonymousID string) (SignedIn, error) {
	email, err := domain.NormalizeEmail(rawEmail)
	if err != nil {
		return SignedIn{}, err
	}
	if err := s.Ephemeral.CheckOTP(ctx, email, s.otpHash(email, code), OTPMaxAttempts); err != nil {
		return SignedIn{}, err
	}
	return s.signIn(ctx, domain.ExternalIdentity{Provider: domain.ProviderEmail, Subject: email, Email: email}, anonymousID)
}

// SignInWith entra com o ID token do Google ou da Apple (RF-03).
func (s *Service) SignInWith(ctx context.Context, p domain.Provider, idToken, name, anonymousID string) (SignedIn, error) {
	v, ok := s.Providers[p]
	if !ok {
		return SignedIn{}, ErrProviderUnavailable
	}
	id, err := v.Verify(ctx, idToken)
	if err != nil {
		return SignedIn{}, err
	}
	id.Provider = p
	if id.Name == "" {
		id.Name = name // a Apple só entrega o nome ao app, e só no primeiro login
	}
	if id.Name, err = domain.NormalizeName(id.Name); err != nil {
		id.Name = "" // é só sugestão; o cadastro pergunta
	}
	return s.signIn(ctx, id, anonymousID)
}

func (s *Service) signIn(ctx context.Context, id domain.ExternalIdentity, anonymousID string) (SignedIn, error) {
	u, err := s.Users.SignIn(ctx, id, anonymousID)
	if err != nil {
		return SignedIn{}, err
	}
	return s.open(ctx, u)
}

func (s *Service) open(ctx context.Context, u domain.User) (SignedIn, error) {
	id, secret := randomToken(16), randomToken(32)
	sess := Session{UserID: u.ID, Anonymous: u.Anonymous}
	if err := s.Ephemeral.CreateSession(ctx, id, sha(secret), sess, RefreshTTL); err != nil {
		return SignedIn{}, err
	}
	t, err := s.tokens(u, id, secret)
	return SignedIn{User: u, Tokens: t}, err
}

// Refresh troca o token de refresh por um novo par (rotação).
func (s *Service) Refresh(ctx context.Context, refresh string) (SignedIn, error) {
	id, old, ok := strings.Cut(refresh, ".")
	if !ok {
		return SignedIn{}, ErrSession
	}
	secret := randomToken(32)
	sess, err := s.Ephemeral.RotateSession(ctx, id, sha(old), sha(secret), refreshGrace, RefreshTTL)
	if err != nil {
		return SignedIn{}, err
	}
	u, err := s.Users.ByID(ctx, sess.UserID)
	// A sessão anônima não sobrevive ao login: senão, o token antigo, emitido sem
	// prova de identidade, daria acesso à conta que nasceu dele.
	if errors.Is(err, ErrUserNotFound) || (err == nil && u.Anonymous != sess.Anonymous) {
		return SignedIn{}, errors.Join(ErrSession, s.Ephemeral.RevokeSession(ctx, id))
	}
	if err != nil {
		return SignedIn{}, err
	}
	t, err := s.tokens(u, id, secret)
	return SignedIn{User: u, Tokens: t}, err
}

// Logout encerra a sessão. Token desconhecido não é erro: o resultado já é o desejado.
func (s *Service) Logout(ctx context.Context, refresh string) error {
	id, secret, ok := strings.Cut(refresh, ".")
	if !ok {
		return nil
	}
	return s.Ephemeral.DeleteSession(ctx, id, sha(secret))
}

// Me devolve a conta de quem chama.
func (s *Service) Me(ctx context.Context, id string) (domain.User, error) {
	return s.Users.ByID(ctx, id)
}

// UpdateProfile muda nome e/ou interesses; nil deixa como está (RF-05, RF-07).
func (s *Service) UpdateProfile(ctx context.Context, id string, name *string, interests []string) (domain.User, error) {
	if name != nil {
		n, err := domain.NormalizeName(*name)
		if err != nil {
			return domain.User{}, err
		}
		name = &n
	}
	if interests != nil {
		var err error
		if interests, err = domain.NormalizeInterests(interests); err != nil {
			return domain.User{}, err
		}
	}
	return s.Users.UpdateProfile(ctx, id, name, interests)
}

// DeleteAccount exclui a conta (RF-64). As sessões abertas caem na próxima renovação, quando a conta
// não é mais encontrada.
func (s *Service) DeleteAccount(ctx context.Context, id string) error {
	return s.Users.Delete(ctx, id)
}

func (s *Service) tokens(u domain.User, sessionID, secret string) (Tokens, error) {
	access, err := s.Access.IssueAccess(authn.Principal{UserID: u.ID, Anonymous: u.Anonymous, Admin: s.IsAdmin(u)}, AccessTTL)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{Access: access, ExpiresIn: AccessTTL, Refresh: sessionID + "." + secret}, nil
}

// otpHash usa HMAC: com só um milhão de códigos, um hash simples seria revertido na hora.
func (s *Service) otpHash(email, code string) string {
	m := hmac.New(sha256.New, s.OTPKey)
	m.Write([]byte(email + "\x00" + code))
	return hex.EncodeToString(m.Sum(nil))
}

func randomToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b) // crypto/rand.Read nunca devolve erro
	return base64.RawURLEncoding.EncodeToString(b)
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
