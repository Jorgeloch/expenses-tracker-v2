package application

// PasswordHasher hashes and checks passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	// Matches reports whether password produces hash.
	Matches(hash, password string) bool
}
