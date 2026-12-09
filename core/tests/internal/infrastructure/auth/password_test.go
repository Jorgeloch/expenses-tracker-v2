package auth_test

import (
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/auth"
)

// fastParams keep the tests quick; production uses auth.DefaultArgon2Params.
var fastParams = auth.Argon2Params{Memory: 1024, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32}

func TestArgon2Hasher(t *testing.T) {
	h := auth.Argon2Hasher{Params: fastParams}
	hash, err := h.Hash("s3cret-pass")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Errorf("unexpected hash format %q", hash)
	}
	if !h.Matches(hash, "s3cret-pass") || h.Matches(hash, "s3cret-pasS") || h.Matches(hash, "") {
		t.Error("Matches gave a wrong answer")
	}
	if again, _ := h.Hash("s3cret-pass"); again == hash {
		t.Error("two hashes of the same password must differ (random salt)")
	}
}

func TestArgon2ReadsParamsFromHash(t *testing.T) {
	old, _ := auth.Argon2Hasher{Params: fastParams}.Hash("s3cret-pass")
	stronger := auth.Argon2Hasher{Params: auth.Argon2Params{Memory: 2048, Iterations: 2, Parallelism: 2, SaltLength: 16, KeyLength: 32}}
	if !stronger.Matches(old, "s3cret-pass") {
		t.Error("changing the parameters must not break existing hashes")
	}
}

func TestArgon2DefaultParams(t *testing.T) {
	if testing.Short() {
		t.Skip("uses 64 MiB")
	}
	hash, err := auth.Argon2Hasher{}.Hash("s3cret-pass")
	if err != nil || !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatalf("default hash = %q, %v", hash, err)
	}
	if !(auth.Argon2Hasher{}).Matches(hash, "s3cret-pass") {
		t.Error("default hash doesn't match")
	}
}

func TestArgon2RejectsMalformedHashes(t *testing.T) {
	h := auth.Argon2Hasher{Params: fastParams}
	good, _ := h.Hash("s3cret-pass")
	parts := strings.Split(good, "$")
	for name, hash := range map[string]string{
		"empty":         "",
		"bcrypt":        "$2a$10$abcdefghijklmnopqrstuuabcdefghijklmnopqrstuvwxyzabcde",
		"argon2i":       strings.Replace(good, "argon2id", "argon2i", 1),
		"wrong version": strings.Replace(good, "v=19", "v=16", 1),
		"huge memory":   strings.Replace(good, "m=1024", "m=99999999", 1),
		"zero passes":   strings.Replace(good, "t=1", "t=0", 1),
		"bad salt":      strings.Join([]string{"", parts[1], parts[2], parts[3], "!!", parts[5]}, "$"),
		"missing hash":  strings.Join(parts[:5], "$"),
	} {
		if h.Matches(hash, "s3cret-pass") {
			t.Errorf("%s: malformed hash matched", name)
		}
	}
}
