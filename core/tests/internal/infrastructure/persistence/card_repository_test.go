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

func TestCardRepositoryLastDigitsAreUniquePerLiveAccount(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.CardRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)

	first, _ := entity.NewCard(a, "9420", "")
	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("Create: %v", err)
	}
	dup, _ := entity.NewCard(a, "9420", "")
	if err := repo.Create(ctx, dup); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("duplicate digits = %v, want conflict", err)
	}

	second, _ := entity.NewCard(a, "2265", "")
	_ = repo.Create(ctx, second)
	second.LastDigits = "9420"
	if err := repo.Update(ctx, second); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("update to taken digits = %v, want conflict", err)
	}

	// The partial index frees the digits once the card is soft-deleted.
	if err := repo.SoftDelete(ctx, me.ID, first.ID); err != nil {
		t.Fatalf("SoftDelete: %v", err)
	}
	if err := repo.Create(ctx, dup); err != nil {
		t.Errorf("digits of a deleted card should be reusable: %v", err)
	}
	if cards, _ := ts.Rows(repo.ListByBankAccount(ctx, me.ID, a.ID, repository.All)); len(cards) != 2 || cards[0].LastDigits != "2265" {
		t.Errorf("ListByBankAccount = %+v", cards)
	}

	if err := repo.SoftDeleteByBankAccount(ctx, me.ID, a.ID); err != nil {
		t.Fatalf("SoftDeleteByBankAccount: %v", err)
	}
	if cards, _ := ts.Rows(repo.ListByBankAccount(ctx, me.ID, a.ID, repository.All)); len(cards) != 0 {
		t.Errorf("%d cards left after the cascade", len(cards))
	}
}
