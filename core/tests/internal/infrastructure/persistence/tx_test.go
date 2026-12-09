package persistence_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestTxManagerRollsBack(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.UserRepository{DB: db}
	tx := persistence.TxManager{DB: db}
	ctx := context.Background()

	u := newTestUser(t, "jorge@example.com")
	boom := errors.New("boom")
	err := tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := repo.Create(ctx, u); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("WithinTx = %v, want boom", err)
	}
	if _, err := repo.FindByID(ctx, u.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("rolled-back user exists: %v", err)
	}
}

func TestTxManagerCommits(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.UserRepository{DB: db}
	tx := persistence.TxManager{DB: db}
	ctx := context.Background()

	u := newTestUser(t, "jorge@example.com")
	err := tx.WithinTx(ctx, func(ctx context.Context) error {
		// A nested call joins the outer transaction.
		return tx.WithinTx(ctx, func(ctx context.Context) error { return repo.Create(ctx, u) })
	})
	if err != nil {
		t.Fatalf("WithinTx: %v", err)
	}
	if _, err := repo.FindByID(ctx, u.ID); err != nil {
		t.Errorf("committed user missing: %v", err)
	}
}
