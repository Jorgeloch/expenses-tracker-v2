package recurringexpense_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCreateRecurringExpenseOnACard(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, c := f.accountWithCard(t, ctx)
	monthly := appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-11-15"}

	got, err := f.create.Execute(ctx, dto.CreateRecurringExpenseRequestDTO{
		Description: "Streaming", Amount: "39.90", Recurrence: monthly,
		BankAccountID: ts.Ptr(a.ID.String()), CardID: ts.Ptr(c.ID.String()),
	})
	if err != nil || *got.BankAccountID != a.ID.String() || *got.CardID != c.ID.String() {
		t.Fatalf("create = %+v, %v", got, err)
	}

	stranger, _ := ts.UserContext(t)
	for name, tt := range map[string]struct {
		in   dto.CreateRecurringExpenseRequestDTO
		want error
	}{
		"card without account": {dto.CreateRecurringExpenseRequestDTO{Description: "X", Amount: "1", Recurrence: monthly, CardID: ts.Ptr(c.ID.String())}, domainerr.ErrValidation},
		"bad rule":             {dto.CreateRecurringExpenseRequestDTO{Description: "X", Amount: "1", Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY"}}, domainerr.ErrValidation},
	} {
		if _, err := f.create.Execute(ctx, tt.in); !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, want %v", name, err, tt.want)
		}
	}
	if _, err := f.create.Execute(stranger, dto.CreateRecurringExpenseRequestDTO{
		Description: "X", Amount: "1", Recurrence: monthly, BankAccountID: ts.Ptr(a.ID.String()),
	}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's account = %v, want not found", err)
	}
}
