package infra

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"bora/services/api/internal/modules/identity/internal/app"
	"bora/services/api/internal/platform/authn"
)

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func sign(t *testing.T, k *rsa.PrivateKey, kid string, c jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(k)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOIDC(t *testing.T) {
	key, other := newKey(t), newKey(t)
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "k1",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": "AQAB",
		}}})
	}))
	defer srv.Close()
	o := newOIDC([]string{"https://emissor"}, []string{"app-a", "app-b"}, srv.URL)

	base := jwt.MapClaims{
		"iss": "https://emissor", "aud": "app-b", "sub": "123", "exp": time.Now().Add(time.Hour).Unix(),
		"email": "Ana@Email.com", "email_verified": true, "given_name": "Ana",
	}
	with := func(changes jwt.MapClaims) jwt.MapClaims {
		c := maps.Clone(base)
		for k, v := range changes {
			if v == nil {
				delete(c, k)
			} else {
				c[k] = v
			}
		}
		return c
	}

	id, err := o.Verify(context.Background(), sign(t, key, "k1", base))
	if err != nil || id.Subject != "123" || id.Email != "ana@email.com" || id.Name != "Ana" {
		t.Fatalf("%+v, %v", id, err)
	}
	for _, v := range []any{"true", true} { // a Apple manda como texto
		if id, err := o.Verify(context.Background(), sign(t, key, "k1", with(jwt.MapClaims{"email_verified": v}))); err != nil || id.Email == "" {
			t.Errorf("email_verified %v: %+v, %v", v, id, err)
		}
	}
	for _, v := range []any{"false", false, nil} {
		if id, err := o.Verify(context.Background(), sign(t, key, "k1", with(jwt.MapClaims{"email_verified": v}))); err != nil || id.Email != "" {
			t.Errorf("e-mail não verificado (%v) não pode ser usado: %+v, %v", v, id, err)
		}
	}

	hs, err := jwt.NewWithClaims(jwt.SigningMethodHS256, base).SignedString([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, base).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	for name, tok := range map[string]string{
		"vazio":             "",
		"outro algoritmo":   hs,
		"sem assinatura":    none,
		"outra chave":       sign(t, other, "k1", base),
		"kid desconhecido":  sign(t, key, "k9", base),
		"outro público":     sign(t, key, "k1", with(jwt.MapClaims{"aud": "outro-app"})),
		"outro emissor":     sign(t, key, "k1", with(jwt.MapClaims{"iss": "https://falso"})),
		"vencido":           sign(t, key, "k1", with(jwt.MapClaims{"exp": time.Now().Add(-time.Hour).Unix()})),
		"sem validade":      sign(t, key, "k1", with(jwt.MapClaims{"exp": nil})),
		"sem identificador": sign(t, key, "k1", with(jwt.MapClaims{"sub": nil})),
	} {
		if _, err := o.Verify(context.Background(), tok); !errors.Is(err, app.ErrIDToken) {
			t.Errorf("%s: erro %v, quero ErrIDToken", name, err)
		}
	}
	if calls != 1 {
		t.Errorf("%d buscas de chaves; kid desconhecido não pode virar chamada ao provedor", calls)
	}
	srv.Close()
	if _, err := newOIDC(o.Issuers, o.Audiences, srv.URL).Verify(context.Background(), sign(t, key, "k1", base)); !errors.Is(err, app.ErrProviderUnavailable) {
		t.Errorf("provedor fora: %v", err)
	}
}

func TestAccess(t *testing.T) {
	a := Access{Key: []byte("chave-a")}
	tok, err := a.IssueAccess(authn.Principal{UserID: "u1", Anonymous: true}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := a.VerifyAccess(tok); err != nil || p.UserID != "u1" || !p.Anonymous {
		t.Errorf("%+v, %v", p, err)
	}
	if _, err := (Access{Key: []byte("chave-b")}).VerifyAccess(tok); err == nil {
		t.Error("aceitou token de outra chave")
	}
	old, _ := a.IssueAccess(authn.Principal{UserID: "u1"}, -time.Minute)
	if _, err := a.VerifyAccess(old); err == nil {
		t.Error("aceitou token vencido")
	}
}
