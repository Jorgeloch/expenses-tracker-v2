package application

// RefreshTokens creates and hashes the opaque secrets of refresh tokens (ADR 0031).
type RefreshTokens interface {
	// New returns a new random secret and its hash, the only part that is stored.
	New() (plain, hash string, err error)
	// Hash returns the hash stored for a secret.
	Hash(plain string) string
}
