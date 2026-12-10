package service_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestProjectionItems(t *testing.T) {
	f := newProjectionFixture(t)
	items := service.ProjectionItems(f.data, ym(2026, time.December))

	type key struct {
		month valueobject.YearMonth
		kind  service.ProjectionItemKind
	}
	count := map[key]int{}
	sum := map[key]int64{}
	for _, it := range items {
		if it.Competence.After(ym(2026, time.December)) {
			t.Fatalf("item after until: %+v", it)
		}
		k := key{it.Competence, it.Kind}
		count[k]++
		sum[k] += it.Amount.Cents
	}

	nov, dec := ym(2026, time.November), ym(2026, time.December)
	checks := []struct {
		name  string
		k     key
		count int
		cents int64
	}{
		{"salary since January, one a month", key{ym(2026, time.January), service.RecurringIncomeItem}, 1, 500000},
		{"5 Mondays in November, one raised to 600", key{nov, service.RecurringIncomeItem}, 6, 500000 + 4*50000 + 60000},
		{"4 Mondays in December, one skipped", key{dec, service.RecurringIncomeItem}, 4, 500000 + 3*50000},
		{"standalone income in its month", key{ym(2026, time.October), service.StandaloneIncomeItem}, 1, 30000},
		{"cash expense and cash refund by date", key{nov, service.CashExpenseItem}, 2, -10000 + 3000},
		{"no installment on the November bill", key{nov, service.InstallmentItem}, 0, 0},
		{"first installment and the refund on the December bill", key{dec, service.InstallmentItem}, 2, -10000 + 5000},
		{"rent by date, subscription of Nov 8 on the December bill", key{dec, service.RecurringExpenseItem}, 2, -150000 - 3990},
		{"November: rent only (subscription bought on the closing day)", key{nov, service.RecurringExpenseItem}, 1, -150000},
	}
	for _, c := range checks {
		if count[c.k] != c.count || sum[c.k] != c.cents {
			t.Errorf("%s: got %d items summing %d, want %d summing %d", c.name, count[c.k], sum[c.k], c.count, c.cents)
		}
	}

	for i := 1; i < len(items); i++ {
		a, b := items[i-1], items[i]
		if a.Competence.After(b.Competence) || (a.Competence == b.Competence && a.Date.After(b.Date)) {
			t.Fatalf("items out of order at %d: %v %v / %v %v", i, a.Competence, a.Date, b.Competence, b.Date)
		}
	}

	for _, it := range service.ItemsOf(items, dec) {
		if it.SourceID == f.subscription.ID {
			if it.BankAccountID == nil || *it.BankAccountID != f.account.ID {
				t.Errorf("the subscription should be on the account's bill: %+v", it)
			}
			if !it.Date.Equal(date(2026, 11, 8)) {
				t.Errorf("the subscription on the December bill is the Nov 8 one, got %v", it.Date)
			}
		}
		if it.Kind == service.InstallmentItem && !it.Refund && (it.Installment == nil || it.Installment.Number != 1 || it.Installment.Total != 3) {
			t.Errorf("the December installment is 1/3, got %+v", it.Installment)
		}
		if it.Kind == service.RecurringIncomeItem && it.Overridden {
			t.Errorf("no December occurrence is overridden: %+v", it)
		}
	}
}

func TestProjectionItemsCrossTheYear(t *testing.T) {
	f := newProjectionFixture(t)
	items := service.ProjectionItems(f.data, ym(2027, time.March))
	var installments []valueobject.YearMonth
	for _, it := range items {
		if it.Kind == service.InstallmentItem && !it.Refund {
			installments = append(installments, it.Competence)
		}
	}
	want := []valueobject.YearMonth{ym(2026, time.December), ym(2027, time.January), ym(2027, time.February)}
	if len(installments) != len(want) {
		t.Fatalf("installments on %v, want %v", installments, want)
	}
	for i := range want {
		if installments[i] != want[i] {
			t.Errorf("installment %d on %v, want %v", i+1, installments[i], want[i])
		}
	}
}

func TestFirstCompetence(t *testing.T) {
	if _, ok := service.FirstCompetence(nil); ok {
		t.Error("no items has no first competence")
	}
	f := newProjectionFixture(t)
	first, ok := service.FirstCompetence(service.ProjectionItems(f.data, ym(2026, time.December)))
	if !ok || first != ym(2026, time.January) {
		t.Errorf("first = %v (%v), want 2026-01 (the first salary)", first, ok)
	}
}
