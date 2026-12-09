package persistence_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestInvoiceImportRepositoryLifecycle(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.InvoiceImportRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	otherCtx, other := ownerContext(t, db, "other@example.com")
	a := storedAccount(t, db, ctx, me)
	card, _ := entity.NewCard(a, "9420", "")
	_ = persistence.CardRepository{DB: db}.Create(ctx, card)

	// A stored expense the preview can point to.
	e, _ := entity.NewCreditExpense(a, &card, entity.ExpenseDetails{Description: "Uber", Amount: vo.NewMoney(1990), Date: day(2026, 10, 5)}, 1)
	ins, _ := service.GenerateInstallments(e, a)
	_ = persistence.ExpenseRepository{DB: db}.Create(ctx, e, ins)

	requested := vo.YearMonth{Year: 2026, Month: time.November}
	imp, _ := entity.NewInvoiceImport(a, "Nubank.pdf", &requested, time.Date(2026, 12, 8, 14, 3, 0, 0, time.UTC))
	if err := repo.Create(ctx, imp); err != nil {
		t.Fatalf("Create: %v", err)
	}
	for _, step := range []func() error{imp.StartExtracting, imp.StartProcessing} {
		_ = step()
		if err := repo.Update(ctx, imp); err != nil {
			t.Fatalf("Update to %s: %v", imp.Status, err)
		}
	}

	rows := []entity.InvoiceRow{
		{Position: 0, Match: vo.Matched, CardID: &card.ID, MatchedExpenseID: &e.ID, Line: vo.InvoiceLine{
			Bank: "nubank", Date: day(2026, 10, 5), Amount: vo.NewMoney(1990), Description: "Uber", CardDigits: "9420", Kind: vo.Purchase}},
		{Position: 1, Match: vo.UnknownCard, Line: vo.InvoiceLine{
			Bank: "nubank", Date: day(2026, 8, 20), Amount: vo.NewMoney(10000), Description: "Notebook", CardDigits: "2265", Kind: vo.Purchase,
			Installment: &vo.InstallmentRef{Number: 3, Total: 12}}},
		{Position: 2, Match: vo.Missing, Line: vo.InvoiceLine{
			Bank: "nubank", Date: day(2026, 10, 31), Amount: vo.NewMoney(123), Description: "IOF", Kind: vo.Fee}},
	}
	_ = imp.Conclude(requested, rows)
	if err := repo.Update(ctx, imp); err != nil {
		t.Fatalf("Update to CONCLUDED: %v", err)
	}

	got, err := repo.FindByID(ctx, me.ID, imp.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if !reflect.DeepEqual(got, imp) {
		t.Errorf("round trip changed the import:\n got %+v\nwant %+v", got, imp)
	}
	if _, err := repo.FindByID(otherCtx, other.ID, imp.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's import = %v, want not found", err)
	}

	// The stored status guards transitions: confirming twice can't both succeed.
	first, second := got, got
	_, _ = first.Confirm(nil)
	_, _ = second.Confirm(nil)
	if err := repo.Update(ctx, first); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if err := repo.Update(ctx, second); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("second confirm = %v, want conflict", err)
	}
	if again, _ := repo.FindByID(ctx, me.ID, imp.ID); len(again.Rows) != 3 {
		t.Errorf("rows must be stored once, got %d", len(again.Rows))
	}

	list, _ := repo.ListByUser(ctx, me.ID)
	if len(list) != 1 || list[0].Rows != nil || list[0].Status != vo.ImportConfirmed {
		t.Errorf("ListByUser = %+v", list)
	}
}

func TestInvoiceImportRepositoryFailInterrupted(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.InvoiceImportRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)

	queued, _ := entity.NewInvoiceImport(a, "a.pdf", nil, time.Now())
	extracting, _ := entity.NewInvoiceImport(a, "b.pdf", nil, time.Now())
	failed, _ := entity.NewInvoiceImport(a, "c.pdf", nil, time.Now())
	for _, imp := range []*entity.InvoiceImport{&queued, &extracting, &failed} {
		_ = repo.Create(ctx, *imp)
	}
	_ = extracting.StartExtracting()
	_ = repo.Update(ctx, extracting)
	_ = failed.Fail("bad layout")
	_ = repo.Update(ctx, failed)

	n, err := repo.FailInterrupted(ctx, "interrupted")
	if err != nil || n != 2 {
		t.Fatalf("FailInterrupted = %d, %v; want 2", n, err)
	}
	for _, imp := range []entity.InvoiceImport{queued, extracting} {
		got, _ := repo.FindByID(ctx, me.ID, imp.ID)
		if got.Status != vo.ImportFailed || got.Error != "interrupted" {
			t.Errorf("%s = %s %q", imp.FileName, got.Status, got.Error)
		}
	}
	if got, _ := repo.FindByID(ctx, me.ID, failed.ID); got.Error != "bad layout" {
		t.Errorf("an import that had already failed keeps its reason, got %q", got.Error)
	}
}

func TestExpenseRepositoryListByBillsAndSourceImport(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.ExpenseRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)
	other := storedAccount(t, db, ctx, me)

	imp, _ := entity.NewInvoiceImport(a, "x.pdf", nil, time.Now())
	_ = persistence.InvoiceImportRepository{DB: db}.Create(ctx, imp)

	create := func(account entity.BankAccount, d time.Time, n int, source vo.ExpenseSource) entity.Expense {
		e, _ := entity.NewCreditExpense(account, nil, entity.ExpenseDetails{Description: "X", Amount: vo.NewMoney(300), Source: source, Date: d}, n)
		if source == vo.SourceInvoice {
			e.SourceImportID = &imp.ID
		}
		ins, _ := service.GenerateInstallments(e, account)
		if err := repo.Create(ctx, e, ins); err != nil {
			t.Fatal(err)
		}
		return e
	}
	spanning := create(a, day(2026, 8, 20), 3, vo.SourceInvoice) // Sep, Oct, Nov bills
	create(a, day(2026, 12, 20), 1, vo.SourceManual)             // January bill
	create(other, day(2026, 10, 20), 1, vo.SourceManual)         // other account

	nov := vo.YearMonth{Year: 2026, Month: time.November}
	got, err := repo.ListByBills(ctx, me.ID, a.ID, nov, nov)
	if err != nil || len(got) != 1 || got[0].Expense.ID != spanning.ID || len(got[0].Installments) != 3 {
		t.Fatalf("ListByBills = %+v, %v", got, err)
	}
	if *got[0].Expense.SourceImportID != imp.ID {
		t.Error("source_import_id not stored")
	}
}
