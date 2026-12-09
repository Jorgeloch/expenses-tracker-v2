package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// stored builds a stored credit expense with its installments, as created manually.
func stored(t *testing.T, a entity.BankAccount, card *entity.Card, d time.Time, c int64, description string, kind vo.ExpenseKind, n int) repository.ExpenseWithInstallments {
	t.Helper()
	e, err := entity.NewCreditExpense(a, card, entity.ExpenseDetails{Description: description, Amount: cents(c), Kind: kind, Date: d}, n)
	if err != nil {
		t.Fatal(err)
	}
	ins, err := service.GenerateInstallments(e, a)
	if err != nil {
		t.Fatal(err)
	}
	return repository.ExpenseWithInstallments{Expense: e, Installments: ins}
}

func TestReconcile(t *testing.T) {
	a := newAccount(t, 1, 9)
	card, _ := entity.NewCard(a, "9420", "")
	nov := ym(2026, time.November)

	uber := stored(t, a, &card, date(2026, 10, 5), 1990, "DL *UberRides", vo.Purchase, 1)
	latam := stored(t, a, &card, date(2026, 9, 12), 71052, "Latam Dcp", vo.Purchase, 3)          // 2/3 on Nov
	forgotten := stored(t, a, &card, date(2026, 10, 15), 5000, "Not on invoice", vo.Purchase, 1) // EXTRA
	otherBill := stored(t, a, &card, date(2026, 11, 3), 7000, "December bill", vo.Purchase, 1)   // not EXTRA
	cash, _ := entity.NewCashExpense(a.UserID, entity.ExpenseDetails{Description: "Cash", Amount: cents(1990), Date: date(2026, 10, 5)})

	lines := []vo.InvoiceLine{
		line("nubank", date(2026, 10, 5), 1990, "dl*uberrides", "9420", vo.Purchase, 0, 0),  // 0 matched
		line("nubank", date(2026, 10, 5), 1990, "DL *UberRides", "9420", vo.Purchase, 0, 0), // 1 second identical ride: missing
		line("nubank", date(2026, 9, 12), 23684, "Latam Dcp", "9420", vo.Purchase, 2, 3),    // 2 matched installment
		line("nubank", date(2026, 9, 12), 23684, "Latam Dcp", "9420", vo.Purchase, 3, 3),    // 3 3/3 isn't on this bill
		line("nubank", date(2026, 8, 20), 10000, "Notebook", "2265", vo.Purchase, 3, 12),    // 4 unknown card
		line("nubank", date(2026, 10, 31), 1234, "IOF", "", vo.Fee, 0, 0),                   // 5 no card: missing
		line("nubank", date(2026, 10, 20), 1990, "DL *UberRides", "9420", vo.Refund, 0, 0),  // 6 refund ≠ purchase
	}
	rows, err := service.Reconcile(a, []entity.Card{card}, lines, service.BillRecords{
		Expenses: []repository.ExpenseWithInstallments{uber, latam, forgotten, otherBill, {Expense: cash}},
	}, nov)
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}

	want := []vo.MatchStatus{vo.Matched, vo.Missing, vo.Matched, vo.Missing, vo.UnknownCard, vo.Missing, vo.Missing, vo.Extra}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows: %+v", len(rows), rows)
	}
	for i, r := range rows {
		if r.Position != i || r.Match != want[i] {
			t.Errorf("row %d = %s (position %d), want %s", i, r.Match, r.Position, want[i])
		}
	}
	if *rows[0].MatchedExpenseID != uber.Expense.ID || *rows[2].MatchedExpenseID != latam.Expense.ID {
		t.Error("matched rows must point to their stored expense")
	}
	if *rows[1].CardID != card.ID || rows[4].CardID != nil || rows[5].CardID != nil {
		t.Error("card IDs are resolved from the account's cards")
	}
	extra := rows[7]
	if *extra.MatchedExpenseID != forgotten.Expense.ID || extra.Line.CardDigits != "9420" || extra.Line.Amount != cents(5000) {
		t.Errorf("extra row = %+v", extra)
	}
}

func TestReconcileMatchesAPurchaseStoredOnANeighboringBill(t *testing.T) {
	a := newAccount(t, 1, 9)
	// Stored on December's bill (bought on the closing day), but the bank put it on November's.
	s := stored(t, a, nil, date(2026, 11, 1), 500, "Pix", vo.Purchase, 1)
	rows, _ := service.Reconcile(a, nil, []vo.InvoiceLine{line("nubank", date(2026, 11, 1), 500, "Pix", "", vo.Purchase, 0, 0)},
		service.BillRecords{Expenses: []repository.ExpenseWithInstallments{s}}, ym(2026, time.November))
	if len(rows) != 1 || rows[0].Match != vo.Matched {
		t.Errorf("rows = %+v", rows)
	}
}

func TestReconcilePrefersTheSameDescription(t *testing.T) {
	a := newAccount(t, 1, 9)
	other := stored(t, a, nil, date(2026, 10, 5), 1000, "Bakery", vo.Purchase, 1)
	same := stored(t, a, nil, date(2026, 10, 5), 1000, "Pharmacy", vo.Purchase, 1)
	rows, _ := service.Reconcile(a, nil, []vo.InvoiceLine{line("nubank", date(2026, 10, 5), 1000, "PHARMACY", "", vo.Purchase, 0, 0)},
		service.BillRecords{Expenses: []repository.ExpenseWithInstallments{other, same}}, ym(2026, time.November))
	if *rows[0].MatchedExpenseID != same.Expense.ID {
		t.Error("the stored expense with the same description should be matched")
	}
}

func TestReconcileErrors(t *testing.T) {
	a := newAccount(t, 1, 9)
	if _, err := service.Reconcile(a, nil, nil, service.BillRecords{}, ym(2026, time.November)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("no lines = %v", err)
	}
	inter := []vo.InvoiceLine{line("inter", date(2026, 10, 5), 1000, "X", "", vo.Purchase, 0, 0)}
	if _, err := service.Reconcile(a, nil, inter, service.BillRecords{}, ym(2026, time.November)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("another bank = %v", err)
	}
}

// subscription is a 39.90 monthly recurring expense on the 10th since 2026-08-10, charged to
// card of the account (closing on the 1st, due on the 9th: the Oct 10 charge is on the
// November bill).
func subscription(t *testing.T, a entity.BankAccount, card *entity.Card) entity.RecurringExpense {
	t.Helper()
	rule, err := vo.NewRecurrence(vo.Monthly, 1, date(2026, 8, 10), nil)
	if err != nil {
		t.Fatal(err)
	}
	re, err := entity.NewRecurringExpense(a.UserID, "Netflix.com", cents(3990), rule, entity.RecurringExpenseCharge{Account: &a, Card: card})
	if err != nil {
		t.Fatal(err)
	}
	return re
}

func TestReconcileMatchesRecurringCharges(t *testing.T) {
	a := newAccount(t, 1, 9)
	card, _ := entity.NewCard(a, "9420", "")
	sub := subscription(t, a, &card)
	nov := ym(2026, time.November)
	records := service.BillRecords{Recurring: []entity.RecurringExpense{sub}}

	for _, c := range []struct {
		name string
		day  int
		want vo.MatchStatus
	}{
		{"on the scheduled day", 10, vo.Matched},
		{"billed 3 days late", 13, vo.Matched},
		{"billed 2 days early", 8, vo.Matched},
		{"billed 4 days late", 14, vo.Missing},
	} {
		lines := []vo.InvoiceLine{line("nubank", date(2026, 10, c.day), 3990, "NETFLIX.COM", "9420", vo.Purchase, 0, 0)}
		rows, err := service.Reconcile(a, []entity.Card{card}, lines, records, nov)
		if err != nil {
			t.Fatal(err)
		}
		if rows[0].Match != c.want {
			t.Errorf("%s: %s, want %s", c.name, rows[0].Match, c.want)
		}
		if c.want == vo.Matched && (rows[0].MatchedRecurringExpenseID == nil || *rows[0].MatchedRecurringExpenseID != sub.ID || rows[0].MatchedExpenseID != nil) {
			t.Errorf("%s: the row must point to the recurring expense only: %+v", c.name, rows[0])
		}
		if c.want == vo.Missing && (len(rows) != 2 || rows[1].Match != vo.Extra || *rows[1].MatchedRecurringExpenseID != sub.ID) {
			t.Errorf("%s: the expected charge should be an EXTRA row: %+v", c.name, rows)
		}
	}

	t.Run("another card or amount doesn't match", func(t *testing.T) {
		other, _ := entity.NewCard(a, "2265", "")
		lines := []vo.InvoiceLine{
			line("nubank", date(2026, 10, 10), 3990, "Netflix", "2265", vo.Purchase, 0, 0),
			line("nubank", date(2026, 10, 10), 4590, "Netflix", "9420", vo.Purchase, 0, 0),
		}
		rows, _ := service.Reconcile(a, []entity.Card{card, other}, lines, records, nov)
		if rows[0].Match != vo.Missing || rows[1].Match != vo.Missing {
			t.Errorf("rows = %s, %s", rows[0].Match, rows[1].Match)
		}
	})

	t.Run("a stored expense is preferred", func(t *testing.T) {
		s := stored(t, a, &card, date(2026, 10, 10), 3990, "Netflix", vo.Purchase, 1)
		lines := []vo.InvoiceLine{
			line("nubank", date(2026, 10, 10), 3990, "Netflix", "9420", vo.Purchase, 0, 0),
			line("nubank", date(2026, 10, 10), 3990, "Netflix", "9420", vo.Purchase, 0, 0),
		}
		rows, _ := service.Reconcile(a, []entity.Card{card}, lines,
			service.BillRecords{Expenses: []repository.ExpenseWithInstallments{s}, Recurring: records.Recurring}, nov)
		if rows[0].MatchedExpenseID == nil || *rows[0].MatchedExpenseID != s.Expense.ID {
			t.Errorf("first line should match the stored expense: %+v", rows[0])
		}
		if rows[1].MatchedRecurringExpenseID == nil {
			t.Errorf("second line should match the subscription: %+v", rows[1])
		}
		if len(rows) != 2 {
			t.Errorf("nothing is left unmatched, got %d rows", len(rows))
		}
	})

	t.Run("a skipped occurrence isn't expected", func(t *testing.T) {
		skip, err := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, sub.ID, sub.Recurrence, date(2026, 10, 10), nil, true)
		if err != nil {
			t.Fatal(err)
		}
		lines := []vo.InvoiceLine{line("nubank", date(2026, 10, 20), 1000, "Other", "9420", vo.Purchase, 0, 0)}
		rows, _ := service.Reconcile(a, []entity.Card{card}, lines,
			service.BillRecords{Recurring: records.Recurring, Overrides: []entity.OccurrenceOverride{skip}}, nov)
		if len(rows) != 1 {
			t.Errorf("no EXTRA row for a skipped charge: %+v", rows)
		}
	})

	t.Run("a recurring expense of another account is ignored", func(t *testing.T) {
		b := newAccount(t, 1, 9)
		lines := []vo.InvoiceLine{line("nubank", date(2026, 10, 10), 3990, "Netflix", "", vo.Purchase, 0, 0)}
		rows, _ := service.Reconcile(a, nil, lines, service.BillRecords{Recurring: []entity.RecurringExpense{subscription(t, b, nil)}}, nov)
		if len(rows) != 1 || rows[0].Match != vo.Missing {
			t.Errorf("rows = %+v", rows)
		}
	})
}
