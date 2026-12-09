package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/auth"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestJWTRoundTrip(t *testing.T) {
	j := auth.JWT{Secret: secret, TTL: time.Hour}
	id, _ := valueobject.GenerateID()

	token, err := j.Issue(id)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	got, err := j.Verify(token)
	if err != nil || got != id {
		t.Errorf("Verify = %v, %v; want %v", got, err, id)
	}
}

func TestJWTRejects(t *testing.T) {
	id, _ := valueobject.GenerateID()
	issuedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(t time.Time) func() time.Time { return func() time.Time { return t } }
	valid, _ := auth.JWT{Secret: secret, TTL: time.Hour, Now: at(issuedAt)}.Issue(id)

	noneToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Issuer: auth.IssuerClaim, Subject: id.String(), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	otherIssuer, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: "someone-else", Subject: id.String(), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(secret)

	tests := map[string]struct {
		verifier auth.JWT
		token    string
	}{
		"expired":      {auth.JWT{Secret: secret, Now: at(issuedAt.Add(2 * time.Hour))}, valid},
		"wrong secret": {auth.JWT{Secret: []byte("another-secret-another-secret-xx"), Now: at(issuedAt)}, valid},
		"alg none":     {auth.JWT{Secret: secret}, noneToken},
		"other issuer": {auth.JWT{Secret: secret}, otherIssuer},
		"garbage":      {auth.JWT{Secret: secret}, "not.a.token"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := tt.verifier.Verify(tt.token); !errors.Is(err, domainerr.ErrUnauthorized) {
				t.Errorf("want ErrUnauthorized, got %v", err)
			}
		})
	}
}
