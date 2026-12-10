package persistence_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestBankAccountRepository(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.BankAccountRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	otherCtx, other := ownerContext(t, db, "other@example.com")

	a := storedAccount(t, db, ctx, me)
	storedAccount(t, db, otherCtx, other)

	if got, err := repo.FindByID(ctx, me.ID, a.ID); err != nil || got != a {
		t.Errorf("FindByID = %+v, %v; want %+v", got, err, a)
	}
	if _, err := repo.FindByID(otherCtx, other.ID, a.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's account = %v, want not found", err)
	}
	if list, _ := ts.Rows(repo.ListByUser(ctx, me.ID, repository.All)); len(list) != 1 {
		t.Errorf("ListByUser = %d accounts, want 1", len(list))
	}

	a.Nickname, a.DueDay = "PJ", 10
	if err := repo.Update(ctx, a); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got, _ := repo.FindByID(ctx, me.ID, a.ID); got.Nickname != "PJ" || got.DueDay != 10 {
		t.Errorf("update not saved: %+v", got)
	}

	if err := repo.SoftDelete(otherCtx, other.ID, a.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleting another user's account = %v, want not found", err)
	}
	if err := repo.SoftDelete(ctx, me.ID, a.ID); err != nil {
		t.Fatalf("SoftDelete: %v", err)
	}
	if by := deletedBy(t, db, "bank_accounts", a.ID.Value); by == nil || *by != me.ID.Value {
		t.Errorf("deleted_by = %v", by)
	}
}

func TestBankAccountRepositoryRejectsUnknownBank(t *testing.T) {
	db := openTestDB(t)
	ctx, me := ownerContext(t, db, "me@example.com")
	a, _ := entity.NewBankAccount(me.ID, "itau", "", 1, 9)
	if err := (persistence.BankAccountRepository{DB: db}).Create(ctx, a); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("unknown bank code = %v, want validation error (FK)", err)
	}
}

func TestBankAccountRepositoryPages(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.BankAccountRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	var ids []string
	for range 3 {
		ids = append(ids, storedAccount(t, db, ctx, me).ID.String())
	}
	page, err := repo.ListByUser(ctx, me.ID, repository.Page{Offset: 2, Limit: 2})
	if err != nil || page.Total != 3 || len(page.Items) != 1 || page.Items[0].ID.String() != ids[2] {
		t.Errorf("last page = %+v, %v (oldest first)", page, err)
	}
}
