package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// opaqueTokenBytes is the entropy of a refresh token: 256 bits.
const opaqueTokenBytes = 32

// OpaqueTokens implements application.RefreshTokens: random secrets stored only as their
// SHA-256 (a slow hash is pointless for 256-bit random values).
type OpaqueTokens struct{}

// New returns a new secret (base64url, 43 characters) and its hash.
func (o OpaqueTokens) New() (plain, hash string, err error) {
	raw := make([]byte, opaqueTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generating refresh token: %w", err)
	}
	plain = base64.RawURLEncoding.EncodeToString(raw)
	return plain, o.Hash(plain), nil
}

// Hash returns the hex SHA-256 of a secret.
func (OpaqueTokens) Hash(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
