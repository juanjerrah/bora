package infra

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"bora/services/api/internal/modules/identity/internal/app"
	"bora/services/api/internal/modules/identity/internal/domain"
)

const (
	keysTTL      = time.Hour
	keysMinFetch = time.Minute // um kid inventado não pode virar uma chamada ao provedor por login
)

// OIDC confere o ID token de um provedor: assinatura, emissor, público e validade.
type OIDC struct {
	Issuers   []string
	Audiences []string
	KeysURL   string
	HTTP      *http.Client

	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

// NewGoogle confere ID tokens do Google.
func NewGoogle(clientIDs []string) *OIDC {
	return newOIDC([]string{"https://accounts.google.com", "accounts.google.com"}, clientIDs, "https://www.googleapis.com/oauth2/v3/certs")
}

// NewApple confere ID tokens da Apple.
func NewApple(clientIDs []string) *OIDC {
	return newOIDC([]string{"https://appleid.apple.com"}, clientIDs, "https://appleid.apple.com/auth/keys")
}

func newOIDC(issuers, audiences []string, keysURL string) *OIDC {
	return &OIDC{Issuers: issuers, Audiences: audiences, KeysURL: keysURL, HTTP: &http.Client{Timeout: 5 * time.Second}}
}

type idClaims struct {
	Email         string   `json:"email"`
	EmailVerified flexBool `json:"email_verified"`
	GivenName     string   `json:"given_name"`
	jwt.RegisteredClaims
}

// flexBool aceita true e "true": a Apple já mandou dos dois jeitos.
type flexBool bool

func (b *flexBool) UnmarshalJSON(data []byte) error {
	s := string(data)
	*b = s == "true" || s == `"true"`
	return nil
}

// Verify implementa app.IDTokens.
func (o *OIDC) Verify(ctx context.Context, idToken string) (domain.ExternalIdentity, error) {
	var c idClaims
	var unavailable error
	_, err := jwt.ParseWithClaims(idToken, &c, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		key, err := o.key(ctx, kid)
		if errors.Is(err, app.ErrProviderUnavailable) {
			unavailable = err
		}
		return key, err
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithExpirationRequired(), jwt.WithLeeway(30*time.Second))
	if unavailable != nil {
		return domain.ExternalIdentity{}, unavailable
	}
	if err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: %w", app.ErrIDToken, err)
	}
	if !slices.Contains(o.Issuers, c.Issuer) ||
		!slices.ContainsFunc(c.Audience, func(a string) bool { return slices.Contains(o.Audiences, a) }) ||
		c.Subject == "" {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: emissor ou público não aceito", app.ErrIDToken)
	}
	id := domain.ExternalIdentity{Subject: c.Subject, Name: c.GivenName}
	// Só e-mail verificado pode ligar a uma conta existente.
	if c.EmailVerified {
		if id.Email, err = domain.NormalizeEmail(c.Email); err != nil {
			id.Email = ""
		}
	}
	return id, nil
}

func (o *OIDC) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	k, ok := o.keys[kid]
	age := time.Since(o.fetched)
	if ok && age < keysTTL {
		return k, nil
	}
	if age >= keysMinFetch {
		keys, err := o.fetch(ctx)
		if err == nil {
			o.keys, o.fetched = keys, time.Now()
			k, ok = keys[kid]
		} else if !ok {
			return nil, fmt.Errorf("%w: %w", app.ErrProviderUnavailable, err)
		}
	}
	if !ok {
		return nil, errors.New("chave desconhecida")
	}
	return k, nil
}

func (o *OIDC) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.KeysURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := o.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("chaves do provedor: HTTP %d", res.StatusCode)
	}
	var set struct {
		Keys []struct{ Kty, Kid, N, E string }
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&set); err != nil {
		return nil, err
	}
	keys := make(map[string]*rsa.PublicKey, len(set.Keys))
	for _, k := range set.Keys {
		n, errN := base64.RawURLEncoding.DecodeString(k.N)
		e, errE := base64.RawURLEncoding.DecodeString(k.E)
		if k.Kty != "RSA" || errN != nil || errE != nil || len(n) < 256 || len(e) == 0 || len(e) > 4 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	if len(keys) == 0 {
		return nil, errors.New("o provedor não devolveu chaves")
	}
	return keys, nil
}
