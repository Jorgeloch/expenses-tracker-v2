package auth_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/auth"
)

func TestOpaqueTokensNew(t *testing.T) {
	tokens := auth.OpaqueTokens{}
	seen := map[string]bool{}
	for range 1000 {
		plain, hash, err := tokens.New()
		if err != nil {
			t.Fatal(err)
		}
		if len(plain) != 43 {
			t.Fatalf("len(plain) = %d, want 43 (32 bytes, base64url without padding)", len(plain))
		}
		if raw, err := base64.RawURLEncoding.DecodeString(plain); err != nil || len(raw) != 32 {
			t.Fatalf("plain isn't 32 bytes of base64url: %v", err)
		}
		if seen[plain] {
			t.Fatal("a token repeated")
		}
		seen[plain] = true
		if hash != tokens.Hash(plain) {
			t.Fatal("New must return the hash of the plain token")
		}
		if hash == plain {
			t.Fatal("the hash must differ from the secret")
		}
	}
}

func TestOpaqueTokensHashIsHexSHA256(t *testing.T) {
	sum := sha256.Sum256([]byte("secret"))
	want := hex.EncodeToString(sum[:])
	tokens := auth.OpaqueTokens{}
	if got := tokens.Hash("secret"); got != want || tokens.Hash("secret") != got || tokens.Hash("other") == got {
		t.Errorf("Hash(secret) = %s, want %s (deterministic and input-dependent)", got, want)
	}
}
