package persistence_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestUserRepositoryAudit(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.UserRepository{DB: db}

	u := newTestUser(t, "jorge@example.com")
	if err := repo.Create(actor.WithUser(context.Background(), u.ID), u); err != nil {
		t.Fatalf("create: %v", err)
	}

	row := readUserRow(t, db, u.ID.Value)
	if row.CreatedBy == nil || *row.CreatedBy != u.ID.Value || row.UpdatedBy == nil || row.CreatedAt.IsZero() {
		t.Fatalf("audit columns not set on create: %+v", row)
	}

	// Another actor (e.g. a future admin) updates the user: updated_by changes, created_by doesn't.
	admin := uuid.Must(uuid.NewV7())
	u.Name = "Jorge Loch"
	if err := repo.Update(actor.WithUser(context.Background(), valueobject.IDFromUUID(admin)), u); err != nil {
		t.Fatalf("update: %v", err)
	}
	row = readUserRow(t, db, u.ID.Value)
	if *row.UpdatedBy != admin || *row.CreatedBy != u.ID.Value || !row.UpdatedAt.After(row.CreatedAt) {
		t.Errorf("audit columns wrong after update: %+v", row)
	}
}

func TestUserRepositorySoftDelete(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.UserRepository{DB: db}

	u := newTestUser(t, "jorge@example.com")
	ctx := actor.WithUser(context.Background(), u.ID)
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := repo.SoftDelete(ctx, u.ID); err != nil {
		t.Fatalf("soft delete: %v", err)
	}

	if _, err := repo.FindByID(ctx, u.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleted user still visible: %v", err)
	}
	if err := repo.SoftDelete(ctx, u.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleting twice should be ErrNotFound, got %v", err)
	}

	row := readUserRow(t, db, u.ID.Value)
	if row.DeletedAt == nil || row.DeletedBy == nil || *row.DeletedBy != u.ID.Value {
		t.Errorf("deleted_at/deleted_by not recorded: %+v", row)
	}

	// The partial unique index frees the email of a deleted account.
	again := newTestUser(t, "jorge@example.com")
	if err := repo.Create(actor.WithUser(context.Background(), again.ID), again); err != nil {
		t.Errorf("email of a deleted user should be reusable: %v", err)
	}
}

func TestUserRepositoryDuplicateEmail(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.UserRepository{DB: db}
	ctx := context.Background()

	if err := repo.Create(ctx, newTestUser(t, "jorge@example.com")); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := repo.Create(ctx, newTestUser(t, "jorge@example.com")); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("duplicate email = %v, want ErrConflict", err)
	}
}

func TestUserRepositoryAnonymizeAndDelete(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.UserRepository{DB: db}
	tx := persistence.TxManager{DB: db}

	u := newTestUser(t, "jorge@example.com")
	ctx := actor.WithUser(context.Background(), u.ID)
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Same steps as the DeleteMe use case, against the real database.
	err := tx.WithinTx(ctx, func(ctx context.Context) error {
		u.Anonymize()
		if err := repo.Update(ctx, u); err != nil {
			return err
		}
		return repo.SoftDelete(ctx, u.ID)
	})
	if err != nil {
		t.Fatalf("delete me: %v", err)
	}

	row := readUserRow(t, db, u.ID.Value)
	if row.Name != "" || row.PasswordHash != "" || row.Email != "deleted-"+u.ID.String()+"@anon.invalid" || row.DeletedAt == nil {
		t.Errorf("user not anonymized and deleted: %+v", row)
	}
}
