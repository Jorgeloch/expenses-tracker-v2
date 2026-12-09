package service_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestTagTotals(t *testing.T) {
	f := newReceivableFixture(t)
	a, b, unused := f.tag, newID(t), newID(t)
	// Overlapping expense in two tags, with a 50% person share that must be ignored.
	cash := f.cash(10000, date(2026, 12, 1), valueobject.Purchase)
	f.assign(valueobject.TaggedExpense, cash.ID, a, pctShare(t, "50"))
	f.assign(valueobject.TaggedExpense, cash.ID, b, nil)
	// Refund subtracts.
	refund := f.cash(3000, date(2026, 12, 2), valueobject.Refund)
	f.assign(valueobject.TaggedExpense, refund.ID, a, nil)
	// 3 installments on Dec, Jan, Feb bills: only Dec and Jan inside the range.
	credit := f.credit(30000, date(2026, 11, 20), valueobject.Purchase, 3)
	f.assign(valueobject.TaggedExpense, credit.Expense.ID, b, nil)
	// Occurrences: Dec 5, Jan 5 (overridden to 50.00), Feb 5 skipped; Nov out of range.
	re := f.recurring(3990, date(2026, 11, 5), false)
	f.assign(valueobject.TaggedRecurringExpense, re.SeriesID, b, nil)
	raise := cents(5000)
	o1, _ := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, re.ID, re.Recurrence, date(2027, 1, 5), &raise, false)
	o2, _ := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, re.ID, re.Recurrence, date(2027, 2, 5), nil, true)
	f.data.Overrides = []entity.OccurrenceOverride{o1, o2}
	// Incomes; one outside the range.
	in := f.income(20000, date(2026, 12, 4))
	f.assign(valueobject.TaggedIncome, in.SeriesID, a, nil)
	old := f.income(99900, date(2026, 10, 4))
	f.assign(valueobject.TaggedIncome, old.SeriesID, a, nil)
	// Untagged expense.
	f.cash(77700, date(2026, 12, 6), valueobject.Purchase)

	got := service.TagTotals(f.data, f.assigns, ym(2026, 12), ym(2027, 1))
	wantA := service.TagTotal{TagID: a, Expenses: cents(10000 - 3000), Incomes: cents(20000)}
	// Dec: installment 10000 + occurrence 3990 + cash 10000; Jan: 10000 + 5000.
	wantB := service.TagTotal{TagID: b, Expenses: cents(10000 + 10000 + 3990 + 10000 + 5000)}
	if got[a] != wantA {
		t.Errorf("a: %+v, want %+v", got[a], wantA)
	}
	if got[b] != wantB {
		t.Errorf("b: %+v, want %+v", got[b], wantB)
	}
	if _, ok := got[unused]; ok || len(got) != 2 {
		t.Errorf("a tag with nothing is absent: %v", got)
	}
}
