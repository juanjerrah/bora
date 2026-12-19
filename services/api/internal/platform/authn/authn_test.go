package authn

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeVerifier map[string]Principal

func (f fakeVerifier) VerifyAccess(token string) (Principal, error) {
	if p, ok := f[token]; ok {
		return p, nil
	}
	return Principal{}, errors.New("inválido")
}

func TestRequire(t *testing.T) {
	v := fakeVerifier{"anon": {UserID: "a", Anonymous: true}, "conta": {UserID: "c"}}
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }
	cases := []struct {
		name, header        string
		require, reqAccount int
	}{
		{"sem token", "", 401, 401},
		{"token inválido", "Bearer xxx", 401, 401},
		{"outro esquema", "Basic conta", 401, 401},
		{"anônima", "Bearer anon", 204, 403},
		{"conta", "bearer conta", 204, 204},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for h, want := range map[*http.HandlerFunc]int{ptr(Require(ok)): c.require, ptr(RequireAccount(ok)): c.reqAccount} {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				if c.header != "" {
					req.Header.Set("Authorization", c.header)
				}
				rec := httptest.NewRecorder()
				Middleware(v)(*h).ServeHTTP(rec, req)
				if rec.Code != want {
					t.Errorf("status %d, quero %d", rec.Code, want)
				}
			}
		})
	}
}

func ptr(h http.HandlerFunc) *http.HandlerFunc { return &h }
