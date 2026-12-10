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

func TestCreateRecurringExpenseRunsTheTagRules(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.rule(t, ctx, "rent", f.tag(t, ctx, "Home", false))
	got := f.rent(t, ctx)
	if len(got.Tags) != 1 || got.Tags[0].Name != "Home" || got.Tags[0].Source != "RULE" {
		t.Errorf("tags = %+v", got.Tags)
	}
	other, err := f.create.Execute(ctx, dto.CreateRecurringExpenseRequestDTO{
		Description: "Gym", Amount: "10", Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-01-10"},
	})
	if err != nil || other.Tags == nil || len(other.Tags) != 0 {
		t.Errorf("no matching rule: %#v, %v; want []", other.Tags, err)
	}
}
