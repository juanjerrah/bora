package infra

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"bora/services/api/internal/platform/authn"
)

const (
	issuer   = "bora"
	audience = "bora-api"
)

type accessClaims struct {
	Anonymous bool `json:"anon"`
	Admin     bool `json:"adm,omitempty"`
	jwt.RegisteredClaims
}

// Access emite e confere o token de acesso (JWT HS256).
type Access struct{ Key []byte }

// IssueAccess assina um token para quem está em p.
func (a Access) IssueAccess(p authn.Principal, ttl time.Duration) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		Anonymous: p.Anonymous,
		Admin:     p.Admin,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			Subject:   p.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}).SignedString(a.Key)
}

// VerifyAccess implementa authn.Verifier.
func (a Access) VerifyAccess(token string) (authn.Principal, error) {
	var c accessClaims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return a.Key, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return authn.Principal{}, err
	}
	if c.Subject == "" {
		return authn.Principal{}, errors.New("token sem sub")
	}
	return authn.Principal{UserID: c.Subject, Anonymous: c.Anonymous, Admin: c.Admin}, nil
}
