package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IssuerClaim is the `iss` claim of every token, checked on verification.
const IssuerClaim = "expenses-tracker"

// JWT issues and verifies HS256 access tokens whose subject is the user ID.
type JWT struct {
	Secret []byte
	TTL    time.Duration
	// Now returns the current time. Defaults to time.Now; tests override it.
	Now func() time.Time
}

// Issue implements application.TokenIssuer.
func (j JWT) Issue(userID valueobject.ID) (string, error) {
	now := j.now()
	claims := jwt.RegisteredClaims{
		Issuer:    IssuerClaim,
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(j.TTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.Secret)
}

// Verify checks the signature, algorithm, issuer and expiry, and returns the user ID.
// Any problem returns domainerr.ErrUnauthorized.
func (j JWT) Verify(token string) (valueobject.ID, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return j.Secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(IssuerClaim),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(j.now),
	)
	if err != nil {
		return valueobject.ID{}, fmt.Errorf("%w: invalid token", domainerr.ErrUnauthorized)
	}

	id, err := valueobject.FromString(claims.Subject)
	if err != nil {
		return valueobject.ID{}, fmt.Errorf("%w: invalid token subject", domainerr.ErrUnauthorized)
	}
	return id, nil
}

func (j JWT) now() time.Time {
	if j.Now != nil {
		return j.Now()
	}
	return time.Now()
}
