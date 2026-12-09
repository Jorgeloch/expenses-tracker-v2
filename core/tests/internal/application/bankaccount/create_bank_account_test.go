package bankaccount_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCreateBankAccount(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.mustCreate(t, ctx)
	if a.ID == "" || a.BankCode != "nubank" || a.Nickname != "Personal" || a.ClosingDay != 1 || a.DueDay != 9 {
		t.Errorf("unexpected account %+v", a)
	}
	// A second account at the same bank is fine (e.g. personal and business).
	f.mustCreate(t, ctx)
}

func TestCreateBankAccountErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	if _, err := f.create.Execute(ctx, dto.CreateBankAccountRequestDTO{BankCode: "itau", ClosingDay: 1, DueDay: 9}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("unknown bank = %v, want validation error", err)
	}
	if _, err := f.create.Execute(ctx, dto.CreateBankAccountRequestDTO{BankCode: "nubank"}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("missing days = %v, want validation error", err)
	}
	if _, err := f.create.Execute(context.Background(), dto.CreateBankAccountRequestDTO{BankCode: "nubank", ClosingDay: 1, DueDay: 9}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("no actor = %v, want unauthorized", err)
	}
}
