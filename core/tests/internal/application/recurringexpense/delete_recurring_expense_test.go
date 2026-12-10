package recurringexpense_test

import (
	"errors"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteRecurringExpenseSeries(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)
	next, _ := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("1950")})

	if err := f.delete.Execute(ctx, next.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := f.get.Execute(ctx, r.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("first segment still visible: %v", err)
	}
	if n := len(f.occurrences(t, ctx, "2026-01-01", "2026-12-31")); n != 0 {
		t.Errorf("%d occurrences left", n)
	}
}

func TestDeleteRecurringExpenseRemovesTheTagsOfTheSeries(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	f.rule(t, ctx, "rent", f.tag(t, ctx, "Home", false))
	r := f.rent(t, ctx)
	next, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("1900")})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.delete.Execute(ctx, next.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := f.repos.TagAssignments.ListByItems(ctx, user, valueobject.TaggedRecurringExpense, []valueobject.ID{ts.MustID(t, r.SeriesID)})
	if len(got) != 0 {
		t.Errorf("%d assignments left", len(got))
	}
}
