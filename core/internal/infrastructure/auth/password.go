// Package auth implements the authentication ports: password hashing (Argon2id) and access
// tokens (JWT).
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2Params are the Argon2id cost parameters.
type Argon2Params struct {
	// Memory in KiB.
	Memory uint32
	// Iterations (passes over the memory).
	Iterations uint32
	// Parallelism (lanes).
	Parallelism uint8
	// SaltLength and KeyLength in bytes.
	SaltLength uint32
	KeyLength  uint32
}

// DefaultArgon2Params is the second recommended option of RFC 9106 (§4): 64 MiB, 3 passes,
// 4 lanes, 128-bit salt, 256-bit tag. It's meant for environments where the first option's
// 2 GiB of memory per hash isn't practical, as in a web API.
var DefaultArgon2Params = Argon2Params{
	Memory:      64 * 1024,
	Iterations:  3,
	Parallelism: 4,
	SaltLength:  16,
	KeyLength:   32,
}

// Limits applied when reading a stored hash, so a corrupted or tampered row can't make
// Matches allocate gigabytes or spin for minutes.
const (
	maxMemoryKiB  = 1024 * 1024 // 1 GiB
	maxIterations = 64
)

var b64 = base64.RawStdEncoding

// Argon2Hasher implements application.PasswordHasher with Argon2id.
//
// Hashes use the PHC string format, which records the algorithm, version, parameters and
// salt next to the hash:
//
//	$argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>
//
// Matches reads the parameters from the stored hash, so raising the defaults later doesn't
// break existing passwords.
type Argon2Hasher struct {
	// Params used for new hashes. The zero value means DefaultArgon2Params.
	Params Argon2Params
}

// Hash implements application.PasswordHasher, using a fresh random salt for every call.
func (h Argon2Hasher) Hash(password string) (string, error) {
	p := h.params()
	salt := make([]byte, p.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, p.Iterations, p.Memory, p.Parallelism, p.KeyLength)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Iterations, p.Parallelism,
		b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Matches implements application.PasswordHasher. The comparison runs in constant time, and
// any malformed hash simply doesn't match.
func (h Argon2Hasher) Matches(encoded, password string) bool {
	p, salt, key, err := decodeHash(encoded)
	if err != nil {
		return false
	}
	other := argon2.IDKey([]byte(password), salt, p.Iterations, p.Memory, p.Parallelism, uint32(len(key)))
	return subtle.ConstantTimeCompare(key, other) == 1
}

func (h Argon2Hasher) params() Argon2Params {
	if h.Params == (Argon2Params{}) {
		return DefaultArgon2Params
	}
	return h.Params
}

var errInvalidHash = errors.New("invalid argon2id hash")

// decodeHash parses a PHC-format Argon2id hash.
func decodeHash(encoded string) (Argon2Params, []byte, []byte, error) {
	// "", "argon2id", "v=19", "m=…,t=…,p=…", salt, hash
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return Argon2Params{}, nil, nil, errInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return Argon2Params{}, nil, nil, errInvalidHash
	}

	var p Argon2Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Iterations, &p.Parallelism); err != nil {
		return Argon2Params{}, nil, nil, errInvalidHash
	}
	if p.Memory == 0 || p.Memory > maxMemoryKiB || p.Iterations == 0 || p.Iterations > maxIterations || p.Parallelism == 0 {
		return Argon2Params{}, nil, nil, errInvalidHash
	}

	salt, err := b64.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return Argon2Params{}, nil, nil, errInvalidHash
	}
	key, err := b64.DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return Argon2Params{}, nil, nil, errInvalidHash
	}
	return p, salt, key, nil
}
