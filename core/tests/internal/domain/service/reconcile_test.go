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
	rows, err := service.Reconcile(a, []entity.Card{card}, lines,
		[]repository.ExpenseWithInstallments{uber, latam, forgotten, otherBill, {Expense: cash}}, nov)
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
		[]repository.ExpenseWithInstallments{s}, ym(2026, time.November))
	if len(rows) != 1 || rows[0].Match != vo.Matched {
		t.Errorf("rows = %+v", rows)
	}
}

func TestReconcilePrefersTheSameDescription(t *testing.T) {
	a := newAccount(t, 1, 9)
	other := stored(t, a, nil, date(2026, 10, 5), 1000, "Bakery", vo.Purchase, 1)
	same := stored(t, a, nil, date(2026, 10, 5), 1000, "Pharmacy", vo.Purchase, 1)
	rows, _ := service.Reconcile(a, nil, []vo.InvoiceLine{line("nubank", date(2026, 10, 5), 1000, "PHARMACY", "", vo.Purchase, 0, 0)},
		[]repository.ExpenseWithInstallments{other, same}, ym(2026, time.November))
	if *rows[0].MatchedExpenseID != same.Expense.ID {
		t.Error("the stored expense with the same description should be matched")
	}
}

func TestReconcileErrors(t *testing.T) {
	a := newAccount(t, 1, 9)
	if _, err := service.Reconcile(a, nil, nil, nil, ym(2026, time.November)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("no lines = %v", err)
	}
	inter := []vo.InvoiceLine{line("inter", date(2026, 10, 5), 1000, "X", "", vo.Purchase, 0, 0)}
	if _, err := service.Reconcile(a, nil, inter, nil, ym(2026, time.November)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("another bank = %v", err)
	}
}
