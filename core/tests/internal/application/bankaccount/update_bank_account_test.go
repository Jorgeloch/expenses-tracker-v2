package bankaccount_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUpdateBankAccount(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.mustCreate(t, ctx)

	got, err := f.update.Execute(ctx, dto.UpdateBankAccountRequestDTO{ID: a.ID, Nickname: ts.Ptr("PJ"), DueDay: ts.Ptr(10)})
	if err != nil || got.Nickname != "PJ" || got.DueDay != 10 || got.ClosingDay != 1 {
		t.Fatalf("update = %+v, %v", got, err)
	}
	if _, err := f.update.Execute(ctx, dto.UpdateBankAccountRequestDTO{ID: a.ID, ClosingDay: ts.Ptr(0)}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("invalid day = %v, want validation error", err)
	}
}
