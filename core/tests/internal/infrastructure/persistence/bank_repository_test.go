package persistence_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestBankRepositoryReadsTheSeed(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.BankRepository{DB: db}

	banks, err := repo.List(context.Background(), repository.All)
	if err != nil || banks.Total != 2 || len(banks.Items) != 2 || banks.Items[0].Code != "inter" || banks.Items[1].Code != "nubank" {
		t.Fatalf("List = %+v, %v", banks, err)
	}
	second, err := repo.List(context.Background(), repository.Page{Offset: 1, Limit: 1})
	if err != nil || second.Total != 2 || len(second.Items) != 1 || second.Items[0].Code != "nubank" {
		t.Errorf("second page = %+v, %v", second, err)
	}
	if b, err := repo.FindByCode(context.Background(), "nubank"); err != nil || b.Name != "Nubank" {
		t.Errorf("FindByCode = %+v, %v", b, err)
	}
	if _, err := repo.FindByCode(context.Background(), "itau"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("unknown code = %v, want not found", err)
	}
}
