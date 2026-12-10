package persistence_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/authsession"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/auth"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

// The revocation that follows a reuse must survive although the refresh call fails: this
// runs the real use case on Postgres.
func TestRefreshSessionReuseRevocationIsCommitted(t *testing.T) {
	db := openTestDB(t)
	tx := persistence.TxManager{DB: db}
	users := persistence.UserRepository{DB: db}
	tokens := persistence.RefreshTokenRepository{DB: db}
	refresh := auth.OpaqueTokens{}
	sessions := authsession.Issuer{
		Tokens:  auth.JWT{Secret: []byte("0123456789abcdef0123456789abcdef"), TTL: 15 * time.Minute},
		Refresh: refresh, Repo: tokens, AccessTTL: 15 * time.Minute, IdleTTL: time.Hour, MaxTTL: 24 * time.Hour,
	}
	uc := user.RefreshSession{Users: users, Refresh: refresh, Tokens: tokens, Sessions: sessions, Tx: tx}

	ctx, u := ownerContext(t, db, "jorge@example.com")
	first, err := sessions.Start(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	next, err := uc.Execute(context.Background(), dto.RefreshSessionRequestDTO{RefreshToken: first.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uc.Execute(context.Background(), dto.RefreshSessionRequestDTO{RefreshToken: first.RefreshToken}); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Fatalf("reuse = %v, want ErrInvalidRefreshToken", err)
	}

	var open int64
	db.Raw("SELECT count(*) FROM refresh_tokens WHERE user_id = ? AND revoked_at IS NULL", u.ID.Value).Scan(&open)
	if open != 0 {
		t.Errorf("%d tokens of the family are still live after the reuse (the revocation was rolled back)", open)
	}
	if _, err := uc.Execute(context.Background(), dto.RefreshSessionRequestDTO{RefreshToken: next.RefreshToken}); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("the successor must be dead, got %v", err)
	}
}
