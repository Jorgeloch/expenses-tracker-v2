package persistence_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestBankRepositoryReadsTheSeed(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.BankRepository{DB: db}

	banks, err := repo.List(context.Background())
	if err != nil || len(banks) != 2 || banks[0].Code != "inter" || banks[1].Code != "nubank" {
		t.Fatalf("List = %+v, %v", banks, err)
	}
	if b, err := repo.FindByCode(context.Background(), "nubank"); err != nil || b.Name != "Nubank" {
		t.Errorf("FindByCode = %+v, %v", b, err)
	}
	if _, err := repo.FindByCode(context.Background(), "itau"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("unknown code = %v, want not found", err)
	}
}
