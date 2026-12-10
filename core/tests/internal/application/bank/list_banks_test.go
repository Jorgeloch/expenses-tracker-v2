package bank_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListBanks(t *testing.T) {
	banks, err := bank.ListBanks{Banks: ts.InMemoryBanks{}}.Execute(context.Background())
	if err != nil || len(banks) != 2 || banks[0].Code != "inter" || banks[1].Name != "Nubank" {
		t.Errorf("ListBanks = %+v, %v", banks, err)
	}
}
