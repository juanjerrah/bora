package identity_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"bora/services/api/internal/modules/identity"
	"bora/services/api/internal/modules/identity/internal/domain"
	"bora/services/api/internal/modules/identity/internal/infra"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/module"
	"bora/services/api/internal/platform/outbox"
)

// Estes testes rodam com `make test-integration`. Criam um banco temporário e o apagam
// no fim; no Redis, usam e-mails e IPs aleatórios, e as chaves expiram sozinhas.

type env struct {
	t   *testing.T
	db  *pgxpool.Pool
	rdb *redis.Client
	h   http.Handler
	ip  string
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func setup(t *testing.T) *env {
	t.Helper()
	dbURL, redisURL := os.Getenv("BORA_TEST_DATABASE_URL"), os.Getenv("BORA_TEST_REDIS_URL")
	if dbURL == "" || redisURL == "" {
		t.Skip("defina BORA_TEST_DATABASE_URL e BORA_TEST_REDIS_URL (make test-integration)")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	name := "bora_test_" + randHex(6)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(opt)
	t.Cleanup(func() {
		db.Close()
		_ = rdb.Close()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("apagar %s: %v", name, err)
		}
		admin.Close()
	})

	files, _ := filepath.Glob("migrations/*.sql")
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(b), "-- +goose Down")
		if _, err := db.Exec(ctx, up); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}

	m := identity.New(module.Deps{Log: slog.New(slog.DiscardHandler), DB: db, Cache: rdb},
		config.Auth{Secret: "segredo-de-teste", OTPPerIPHour: 50})
	mux := http.NewServeMux()
	m.RegisterRoutes(mux)
	return &env{t: t, db: db, rdb: rdb, h: authn.Middleware(m.Verifier())(mux), ip: "ip-" + randHex(6)}
}

type session struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	User         user   `json:"user"`
}

type user struct {
	ID              string   `json:"id"`
	Anonymous       bool     `json:"anonymous"`
	Name            string   `json:"name"`
	Email           *string  `json:"email"`
	Interests       []string `json:"interests"`
	NeedsOnboarding bool     `json:"needs_onboarding"`
}

// do chama a API, confere status e código do problema, e decodifica em out.
func (e *env) do(method, path, token, body string, status int, code string, out any) http.Header {
	e.t.Helper()
	req := httptest.NewRequest(method, "/v1/identity"+path, bytes.NewBufferString(body))
	req.RemoteAddr = e.ip + ":1234"
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != status {
		e.t.Fatalf("%s %s: status %d, quero %d: %s", method, path, rec.Code, status, rec.Body)
	}
	if code != "" {
		var p struct{ Code string }
		_ = json.Unmarshal(rec.Body.Bytes(), &p)
		if p.Code != code {
			e.t.Fatalf("%s %s: código %q, quero %q", method, path, p.Code, code)
		}
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			e.t.Fatal(err)
		}
	}
	return rec.Header()
}

func newEmail() string { return "teste-" + randHex(6) + "@example.com" }

func (e *env) requestCode(email string) string {
	e.t.Helper()
	e.do("POST", "/otp", "", fmt.Sprintf(`{"email":%q,"locale":"pt-BR"}`, email), 202, "", nil)
	var code string
	err := e.db.QueryRow(context.Background(), `SELECT payload->'secret'->>'code' FROM identity.outbox
		WHERE name = 'identity.otp_requested.v1' AND payload->>'email' = $1 ORDER BY occurred_at DESC LIMIT 1`, strings.ToLower(email)).Scan(&code)
	if err != nil || len(code) != 6 {
		e.t.Fatalf("código %q, %v", code, err)
	}
	return code
}

func verifyBody(email, code string) string { return fmt.Sprintf(`{"email":%q,"code":%q}`, email, code) }

func (e *env) signIn(email, anonToken string) session {
	e.t.Helper()
	var s session
	e.do("POST", "/otp/verify", anonToken, verifyBody(email, e.requestCode(email)), 200, "", &s)
	return s
}

func (e *env) anonymous() session {
	e.t.Helper()
	var s session
	e.do("POST", "/anonymous", "", "", 201, "", &s)
	return s
}

func (e *env) count(sql string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func refreshBody(tok string) string { return fmt.Sprintf(`{"refresh_token":%q}`, tok) }

func wrong(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestIntegracao(t *testing.T) {
	e := setup(t)

	t.Run("cadastro por e-mail e perfil", func(t *testing.T) {
		e.t = t
		email := newEmail()
		s := e.signIn(strings.ToUpper(email), "")
		if s.User.Anonymous || s.User.Email == nil || *s.User.Email != email || !s.User.NeedsOnboarding || s.ExpiresIn != 900 {
			t.Fatalf("%+v", s)
		}
		e.do("PATCH", "/me", s.AccessToken, `{"interests":["food","history"]}`, 400, "invalid_request", nil)
		e.do("PATCH", "/me", s.AccessToken, `{"interests":[]}`, 400, "invalid_request", nil)
		e.do("PATCH", "/me", s.AccessToken, `{"name":"  "}`, 400, "invalid_request", nil)
		var u user
		e.do("PATCH", "/me", s.AccessToken, `{"name":" Ana ","interests":["food","history","beaches"]}`, 200, "", &u)
		if u.Name != "Ana" || u.NeedsOnboarding || strings.Join(u.Interests, ",") != "food,history,beaches" {
			t.Fatalf("%+v", u)
		}
		e.do("PATCH", "/me", s.AccessToken, `{"name":"Bia"}`, 200, "", &u)
		if u.Name != "Bia" || len(u.Interests) != 3 {
			t.Fatalf("mudar só o nome mexeu no resto: %+v", u)
		}
		again := e.signIn(email, "")
		if again.User.ID != s.User.ID || again.User.Name != "Bia" {
			t.Fatalf("voltar a entrar criou outra conta: %+v", again.User)
		}
		if n := e.count(`SELECT count(*) FROM identity.outbox WHERE name='identity.user_registered.v1' AND payload->>'user_id'=$1`, s.User.ID); n != 1 {
			t.Errorf("%d eventos user_registered", n)
		}
	})

	t.Run("código errado, gasto e limite", func(t *testing.T) {
		e.t = t
		email := newEmail()
		code := e.requestCode(email)
		e.do("POST", "/otp/verify", "", verifyBody(email, "12a456"), 400, "invalid_request", nil)
		for range 4 {
			e.do("POST", "/otp/verify", "", verifyBody(email, wrong(code)), 422, "otp_invalid", nil)
		}
		e.do("POST", "/otp/verify", "", verifyBody(email, wrong(code)), 422, "otp_expired", nil)
		e.do("POST", "/otp/verify", "", verifyBody(email, code), 422, "otp_expired", nil)

		first := e.requestCode(email)
		second := e.requestCode(email)
		if first != second {
			e.do("POST", "/otp/verify", "", verifyBody(email, first), 422, "otp_invalid", nil)
		}
		e.do("POST", "/otp/verify", "", verifyBody(email, second), 200, "", nil)
		e.do("POST", "/otp/verify", "", verifyBody(email, second), 422, "otp_expired", nil)

		e.requestCode(email)
		e.requestCode(email)
		h := e.do("POST", "/otp", "", fmt.Sprintf(`{"email":%q}`, email), 429, "rate_limited", nil)
		if h.Get("Retry-After") == "" {
			t.Error("429 sem Retry-After")
		}
		e.do("POST", "/otp", "", `{"email":"ana"}`, 400, "invalid_request", nil)
	})

	t.Run("conta anônima vira conta, com o mesmo id", func(t *testing.T) {
		e.t = t
		anon := e.anonymous()
		if !anon.User.Anonymous || anon.User.Email != nil || anon.User.NeedsOnboarding {
			t.Fatalf("%+v", anon.User)
		}
		e.do("GET", "/me", anon.AccessToken, "", 200, "", nil)
		e.do("PATCH", "/me", anon.AccessToken, `{"name":"Ana"}`, 403, "account_required", nil)
		s := e.signIn(newEmail(), anon.AccessToken)
		if s.User.ID != anon.User.ID || s.User.Anonymous {
			t.Fatalf("%+v", s.User)
		}
		// O token antigo não pode dar acesso à conta nova.
		e.do("POST", "/refresh", "", refreshBody(anon.RefreshToken), 401, "unauthorized", nil)
		e.do("POST", "/refresh", "", refreshBody(s.RefreshToken), 200, "", nil)
	})

	t.Run("anônima se une a conta que já existe", func(t *testing.T) {
		e.t = t
		email := newEmail()
		acc := e.signIn(email, "")
		anon := e.anonymous()
		s := e.signIn(email, anon.AccessToken)
		if s.User.ID != acc.User.ID {
			t.Fatalf("id %s, quero %s", s.User.ID, acc.User.ID)
		}
		if n := e.count(`SELECT count(*) FROM identity.users WHERE id=$1`, anon.User.ID); n != 0 {
			t.Error("a conta anônima continuou existindo")
		}
		if n := e.count(`SELECT count(*) FROM identity.outbox WHERE name='identity.anonymous_merged.v1'
			AND payload->>'from_user_id'=$1 AND payload->>'to_user_id'=$2`, anon.User.ID, acc.User.ID); n != 1 {
			t.Errorf("%d eventos anonymous_merged", n)
		}
		e.do("GET", "/me", anon.AccessToken, "", 401, "unauthorized", nil)
		e.do("POST", "/refresh", "", refreshBody(anon.RefreshToken), 401, "unauthorized", nil)
	})

	t.Run("token vencido não gasta o código", func(t *testing.T) {
		e.t = t
		email := newEmail()
		code := e.requestCode(email)
		e.do("POST", "/otp/verify", "token-velho", verifyBody(email, code), 401, "unauthorized", nil)
		e.do("POST", "/otp/verify", "", verifyBody(email, code), 200, "", nil)
	})

	t.Run("logins simultâneos criam uma conta só", func(t *testing.T) {
		e.t = t
		email := newEmail()
		users := &infra.Users{DB: e.db, Module: identity.Name}
		ids := make([]string, 8)
		var wg sync.WaitGroup
		for i := range ids {
			wg.Add(1)
			go func() {
				defer wg.Done()
				// Metade pelo e-mail, metade pelo Google com o mesmo e-mail.
				id := domain.ExternalIdentity{Provider: domain.ProviderEmail, Subject: email, Email: email}
				if i%2 == 1 {
					id.Provider, id.Subject = domain.ProviderGoogle, "google-"+email
				}
				u, err := users.SignIn(context.Background(), id, "")
				if err != nil {
					t.Error(err)
				}
				ids[i] = u.ID
			}()
		}
		wg.Wait()
		for _, id := range ids {
			if id != ids[0] {
				t.Fatalf("contas diferentes: %v", ids)
			}
		}
		if n := e.count(`SELECT count(*) FROM identity.auth_identities WHERE user_id = $1`, ids[0]); n != 2 {
			t.Errorf("%d identidades, quero 2", n)
		}
	})

	t.Run("o mesmo código só entra uma vez", func(t *testing.T) {
		e.t = t
		email := newEmail()
		code := e.requestCode(email)
		var wg sync.WaitGroup
		var mu sync.Mutex
		ok := 0
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequest("POST", "/v1/identity/otp/verify", strings.NewReader(verifyBody(email, code)))
				rec := httptest.NewRecorder()
				e.h.ServeHTTP(rec, req)
				if rec.Code == 200 {
					mu.Lock()
					ok++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		if ok != 1 {
			t.Errorf("o mesmo código entrou %d vezes", ok)
		}
	})

	t.Run("rotação, reuso e logout", func(t *testing.T) {
		e.t = t
		s := e.signIn(newEmail(), "")
		var s2, s3 session
		e.do("POST", "/refresh", "", refreshBody(s.RefreshToken), 200, "", &s2)
		// Resposta perdida: repetir logo em seguida ainda funciona.
		e.do("POST", "/refresh", "", refreshBody(s.RefreshToken), 200, "", &s3)
		// s2 foi substituído: usá-lo agora é reuso, e derruba a sessão inteira.
		e.do("POST", "/refresh", "", refreshBody(s2.RefreshToken), 401, "unauthorized", nil)
		e.do("POST", "/refresh", "", refreshBody(s3.RefreshToken), 401, "unauthorized", nil)

		// Fora da tolerância, o token já trocado também derruba.
		s = e.signIn(newEmail(), "")
		e.do("POST", "/refresh", "", refreshBody(s.RefreshToken), 200, "", &s2)
		sid, _, _ := strings.Cut(s.RefreshToken, ".")
		if err := e.rdb.HSet(context.Background(), "refresh:"+sid, "rot", 0).Err(); err != nil {
			t.Fatal(err)
		}
		e.do("POST", "/refresh", "", refreshBody(s.RefreshToken), 401, "unauthorized", nil)
		e.do("POST", "/refresh", "", refreshBody(s2.RefreshToken), 401, "unauthorized", nil)

		s = e.signIn(newEmail(), "")
		e.do("POST", "/logout", "", refreshBody(sid+".chute"), 204, "", nil)
		other, _, _ := strings.Cut(s.RefreshToken, ".")
		e.do("POST", "/logout", "", refreshBody(other+".chute"), 204, "", nil)
		e.do("POST", "/refresh", "", refreshBody(s.RefreshToken), 200, "", &s2)
		e.do("POST", "/logout", "", refreshBody(s2.RefreshToken), 204, "", nil)
		e.do("POST", "/refresh", "", refreshBody(s2.RefreshToken), 401, "unauthorized", nil)
		for _, bad := range []string{"", "x", "a.b"} {
			e.do("POST", "/refresh", "", refreshBody(bad), 401, "unauthorized", nil)
		}
	})

	t.Run("provedor desligado", func(t *testing.T) {
		e.t = t
		e.do("POST", "/google", "", `{"id_token":"x"}`, 503, "provider_unavailable", nil)
	})

	t.Run("excluir a conta apaga o e-mail, derruba a sessão e libera um cadastro novo", func(t *testing.T) {
		e.t = t
		email := newEmail()
		s := e.signIn(email, "")
		if _, err := e.db.Exec(context.Background(), `UPDATE identity.outbox SET published_at = now(), payload = payload - 'secret' WHERE payload ->> 'email' = $1`, email); err != nil {
			t.Fatal(err)
		}
		e.do("DELETE", "/me", s.AccessToken, "", 204, "", nil)
		e.do("GET", "/me", s.AccessToken, "", 401, "unauthorized", nil)
		e.do("POST", "/refresh", "", refreshBody(s.RefreshToken), 401, "unauthorized", nil)
		if n := e.count(`SELECT count(*) FROM identity.outbox WHERE payload ->> 'email' = $1`, email); n != 0 {
			t.Errorf("%d eventos ainda guardam o e-mail", n)
		}
		if n := e.count(`SELECT count(*) FROM identity.outbox WHERE name = 'identity.account_deleted.v1' AND payload ->> 'user_id' = $1`, s.User.ID); n != 1 {
			t.Errorf("%d avisos de exclusão, quero 1", n)
		}
		if again := e.signIn(email, ""); again.User.ID == s.User.ID {
			t.Error("a conta nova reaproveitou a antiga")
		}
	})

	t.Run("o relay publica uma vez e apaga o código", func(t *testing.T) {
		e.t = t
		email := newEmail()
		code := e.requestCode(email)
		ctx, cancel := context.WithCancel(context.Background())
		pub := &capture{stop: cancel, until: email}
		(&outbox.Relay{DB: e.db, Pub: pub, Modules: []string{"identity"}, Interval: 1e7, Log: slog.New(slog.DiscardHandler)}).Run(ctx)
		if !strings.Contains(pub.last, code) {
			t.Errorf("o evento publicado não levou o código: %s", pub.last)
		}
		// O cancelamento vem no meio do lote; uma segunda passada termina o que sobrou.
		ctx2, cancel2 := context.WithCancel(context.Background())
		pub2 := &capture{stop: cancel2, until: "fim"}
		done := make(chan struct{})
		go func() {
			(&outbox.Relay{DB: e.db, Pub: pub2, Modules: []string{"identity"}, Interval: 1e7, Log: slog.New(slog.DiscardHandler)}).Run(ctx2)
			close(done)
		}()
		if _, err := e.db.Exec(context.Background(), `INSERT INTO identity.outbox (name, payload) VALUES ('identity.teste.v1', '{"x":"fim"}')`); err != nil {
			t.Fatal(err)
		}
		<-done
		if n := e.count(`SELECT count(*) FROM identity.outbox WHERE published_at IS NOT NULL AND payload ? 'secret'`); n != 0 {
			t.Errorf("%d eventos publicados ainda guardam o código", n)
		}
	})
}

type capture struct {
	stop  func()
	until string
	last  string
}

func (c *capture) Publish(_ context.Context, e events.Envelope) error {
	c.last = string(e.Payload)
	if strings.Contains(c.last, c.until) {
		c.stop()
	}
	return nil
}
