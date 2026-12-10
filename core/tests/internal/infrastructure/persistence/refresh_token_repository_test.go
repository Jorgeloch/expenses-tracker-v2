package persistence_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

func storedRefreshToken(t *testing.T, db *gorm.DB, ctx context.Context, u entity.User, family valueobject.ID, hash string) entity.RefreshToken {
	t.Helper()
	now := time.Now().UTC()
	tok, err := entity.NewRefreshToken(u.ID, family, hash, now, time.Hour, now.Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := (persistence.RefreshTokenRepository{DB: db}).Create(ctx, tok); err != nil {
		t.Fatalf("create refresh token: %v", err)
	}
	return tok
}

func newFamily(t *testing.T) valueobject.ID {
	t.Helper()
	id, err := valueobject.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestRefreshTokenRepositoryCreateAndFind(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.RefreshTokenRepository{DB: db}
	ctx, u := ownerContext(t, db, "jorge@example.com")
	tok := storedRefreshToken(t, db, ctx, u, newFamily(t), "hash-1")

	var audit struct{ CreatedBy, UpdatedBy *uuid.UUID }
	db.Raw("SELECT created_by, updated_by FROM refresh_tokens WHERE id = ?", tok.ID.Value).Scan(&audit)
	if audit.CreatedBy == nil || *audit.CreatedBy != u.ID.Value {
		t.Errorf("created_by = %v, want the user", audit.CreatedBy)
	}

	got, err := repo.FindByHashForUpdate(ctx, "hash-1")
	if err != nil || got.ID != tok.ID || got.UserID != u.ID || got.FamilyID != tok.FamilyID ||
		!got.ExpiresAt.Equal(tok.ExpiresAt.Truncate(time.Microsecond)) || !got.FamilyExpiresAt.Equal(tok.FamilyExpiresAt.Truncate(time.Microsecond)) ||
		got.UsedAt != nil || got.RevokedAt != nil {
		t.Errorf("FindByHashForUpdate = %+v, %v; want %+v", got, err, tok)
	}
	if _, err := repo.FindByHashForUpdate(ctx, "unknown"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("unknown hash = %v, want not found", err)
	}
	other := newTestUser(t, "other@example.com")
	if err := (persistence.UserRepository{DB: db}).Create(ctx, other); err != nil {
		t.Fatal(err)
	}
	dup, _ := entity.NewRefreshToken(other.ID, newFamily(t), "hash-1", time.Now(), time.Hour, time.Now().Add(time.Hour*2))
	if err := repo.Create(ctx, dup); err == nil {
		t.Error("a duplicate hash must be refused (the unique index covers revoked rows too)")
	}
}

func TestRefreshTokenRepositoryFindsUsedRevokedAndDeletedRows(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.RefreshTokenRepository{DB: db}
	ctx, u := ownerContext(t, db, "jorge@example.com")
	family := newFamily(t)
	tok := storedRefreshToken(t, db, ctx, u, family, "hash-1")

	now := time.Now().UTC()
	tok.MarkUsed(now)
	tok.Revoke(now)
	if err := repo.Update(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE refresh_tokens SET deleted_at = now() WHERE id = ?", tok.ID.Value).Error; err != nil {
		t.Fatal(err)
	}

	got, err := repo.FindByHashForUpdate(ctx, "hash-1")
	if err != nil {
		t.Fatalf("a used, revoked, soft-deleted token must still be found (reuse detection): %v", err)
	}
	if got.UsedAt == nil || got.RevokedAt == nil || !got.WasPresented() {
		t.Errorf("marks lost: %+v", got)
	}
	var audit struct{ UpdatedBy *uuid.UUID }
	db.Raw("SELECT updated_by FROM refresh_tokens WHERE id = ?", tok.ID.Value).Scan(&audit)
	if audit.UpdatedBy == nil || *audit.UpdatedBy != u.ID.Value {
		t.Errorf("updated_by = %v, want the user", audit.UpdatedBy)
	}
}

func TestRefreshTokenRepositoryRevokeFamilyTouchesOnlyTheFamily(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.RefreshTokenRepository{DB: db}
	ctx, u := ownerContext(t, db, "jorge@example.com")
	family, otherFamily := newFamily(t), newFamily(t)
	storedRefreshToken(t, db, ctx, u, family, "a1")
	a2 := storedRefreshToken(t, db, ctx, u, family, "a2")
	storedRefreshToken(t, db, ctx, u, otherFamily, "b1")

	// a2 was revoked earlier; its timestamp must stay.
	earlier := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	a2.Revoke(earlier)
	if err := repo.Update(ctx, a2); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	if err := repo.RevokeFamily(ctx, family, now); err != nil {
		t.Fatal(err)
	}

	revoked := func(hash string) *time.Time {
		tok, err := repo.FindByHashForUpdate(ctx, hash)
		if err != nil {
			t.Fatal(err)
		}
		return tok.RevokedAt
	}
	if at := revoked("a1"); at == nil || !at.Equal(now) {
		t.Errorf("a1 revoked at %v, want %v", at, now)
	}
	if at := revoked("a2"); at == nil || !at.Equal(earlier) {
		t.Errorf("a2 revoked at %v, want its earlier %v", at, earlier)
	}
	if at := revoked("b1"); at != nil {
		t.Errorf("a token of another family was revoked at %v", at)
	}
}

// FOR UPDATE makes two concurrent refreshes of one token take turns: the second one sees
// the used_at the first wrote.
func TestRefreshTokenRepositoryLocksTheRowForUpdate(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.RefreshTokenRepository{DB: db}
	ctx, u := ownerContext(t, db, "jorge@example.com")
	storedRefreshToken(t, db, ctx, u, newFamily(t), "hash-1")

	var mu sync.Mutex
	sawUnused := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := persistence.TxManager{DB: db}.WithinTx(ctx, func(ctx context.Context) error {
				tok, err := repo.FindByHashForUpdate(ctx, "hash-1")
				if err != nil {
					return err
				}
				if tok.UsedAt != nil {
					return nil
				}
				mu.Lock()
				sawUnused++
				mu.Unlock()
				time.Sleep(150 * time.Millisecond) // hold the lock while the other one waits
				tok.MarkUsed(time.Now())
				return repo.Update(ctx, tok)
			})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if sawUnused != 1 {
		t.Errorf("%d transactions saw the token unused, want exactly 1", sawUnused)
	}
}
