package bank_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank/dto"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListBanks(t *testing.T) {
	banks, err := ts.Items(bank.ListBanks{Banks: ts.InMemoryBanks{}}.Execute(context.Background(), dto.ListBanksRequestDTO{}))
	if err != nil || len(banks) != 2 || banks[0].Code != "inter" || banks[1].Name != "Nubank" {
		t.Errorf("ListBanks = %+v, %v", banks, err)
	}
}

func TestListBanksPages(t *testing.T) {
	req := dto.ListBanksRequestDTO{PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(2), PageSize: ts.Ptr(1)}}
	page, err := bank.ListBanks{Banks: ts.InMemoryBanks{}}.Execute(context.Background(), req)
	if err != nil || page.TotalItems != 2 || page.TotalPages != 2 || len(page.Items) != 1 || page.Items[0].Code != "nubank" {
		t.Errorf("page 2 = %+v, %v", page, err)
	}
}
