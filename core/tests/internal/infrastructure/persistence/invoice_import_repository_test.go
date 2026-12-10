package persistence_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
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
	// And a subscription charged to the account.
	rule, _ := vo.NewRecurrence(vo.Monthly, 1, day(2026, 9, 10), nil)
	sub, _ := entity.NewRecurringExpense(me.ID, "Streaming", vo.NewMoney(3990), rule, entity.RecurringExpenseCharge{Account: &a, Card: &card})
	if err := (persistence.RecurringExpenseRepository{DB: db}).Create(ctx, sub); err != nil {
		t.Fatal(err)
	}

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
		{Position: 3, Match: vo.Matched, CardID: &card.ID, MatchedRecurringExpenseID: &sub.ID, Line: vo.InvoiceLine{
			Bank: "nubank", Date: day(2026, 10, 11), Amount: vo.NewMoney(3990), Description: "STREAMING", CardDigits: "9420", Kind: vo.Purchase}},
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
	if again, _ := repo.FindByID(ctx, me.ID, imp.ID); len(again.Rows) != 4 {
		t.Errorf("rows must be stored once, got %d", len(again.Rows))
	}

	list, _ := ts.Rows(repo.ListByUser(ctx, me.ID, repository.All))
	if len(list) != 1 || list[0].Rows != nil || list[0].Status != vo.ImportConfirmed {
		t.Errorf("ListByUser = %+v", list)
	}
}

func TestInvoiceImportRowsPointToOneMatch(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.InvoiceImportRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)
	e, _ := entity.NewCreditExpense(a, nil, entity.ExpenseDetails{Description: "Uber", Amount: vo.NewMoney(1990), Date: day(2026, 10, 5)}, 1)
	ins, _ := service.GenerateInstallments(e, a)
	_ = persistence.ExpenseRepository{DB: db}.Create(ctx, e, ins)
	rule, _ := vo.NewRecurrence(vo.Monthly, 1, day(2026, 9, 10), nil)
	sub, _ := entity.NewRecurringExpense(me.ID, "Streaming", vo.NewMoney(1990), rule, entity.RecurringExpenseCharge{Account: &a})
	_ = persistence.RecurringExpenseRepository{DB: db}.Create(ctx, sub)

	line := vo.InvoiceLine{Bank: "nubank", Date: day(2026, 10, 5), Amount: vo.NewMoney(1990), Description: "Uber", Kind: vo.Purchase}
	for name, row := range map[string]entity.InvoiceRow{
		"both matches":          {Match: vo.Matched, MatchedExpenseID: &e.ID, MatchedRecurringExpenseID: &sub.ID, Line: line},
		"matched without match": {Match: vo.Matched, Line: line},
		"missing with a match":  {Match: vo.Missing, MatchedRecurringExpenseID: &sub.ID, Line: line},
	} {
		imp, _ := entity.NewInvoiceImport(a, "Nubank.pdf", nil, time.Date(2026, 12, 8, 14, 3, 0, 0, time.UTC))
		_ = repo.Create(ctx, imp)
		_ = imp.StartExtracting()
		_ = repo.Update(ctx, imp)
		_ = imp.StartProcessing()
		_ = repo.Update(ctx, imp)
		_ = imp.Conclude(vo.YearMonth{Year: 2026, Month: time.November}, []entity.InvoiceRow{row})
		if err := repo.Update(ctx, imp); err == nil {
			t.Errorf("%s: the schema should reject the row", name)
		}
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

func TestInvoiceImportUpdateIsAtomic(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.InvoiceImportRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)

	processing := func() entity.InvoiceImport {
		imp, _ := entity.NewInvoiceImport(a, "x.pdf", nil, time.Now())
		_ = repo.Create(ctx, imp)
		_ = imp.StartExtracting()
		_ = repo.Update(ctx, imp)
		_ = imp.StartProcessing()
		_ = repo.Update(ctx, imp)
		return imp
	}
	row := func(position int) entity.InvoiceRow {
		return entity.InvoiceRow{Position: position, Match: vo.Missing, Line: vo.InvoiceLine{
			Bank: "nubank", Date: day(2026, 10, 5), Amount: vo.NewMoney(1990), Description: "Uber", Kind: vo.Purchase}}
	}
	november := vo.YearMonth{Year: 2026, Month: time.November}

	// Rows that can't be stored (the same position twice) leave the status untouched.
	imp := processing()
	_ = imp.Conclude(november, []entity.InvoiceRow{row(0), row(0)})
	if err := repo.Update(ctx, imp); err == nil {
		t.Fatal("Update with clashing rows succeeded")
	}
	got, err := repo.FindByID(ctx, me.ID, imp.ID)
	if err != nil || got.Status != vo.ImportProcessing || len(got.Rows) != 0 {
		t.Errorf("after the failed update: %s with %d rows (%v), want PROCESSING with none", got.Status, len(got.Rows), err)
	}

	// An import erased in the meantime can't get rows written back.
	erased := processing()
	if err := db.Exec("UPDATE invoice_imports SET deleted_at = now() WHERE id = ?", erased.ID.Value).Error; err != nil {
		t.Fatal(err)
	}
	_ = erased.Conclude(november, []entity.InvoiceRow{row(0)})
	if err := repo.Update(ctx, erased); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("Update of a deleted import = %v, want conflict", err)
	}
	var rows int64
	db.Raw("SELECT count(*) FROM invoice_import_rows WHERE import_id = ?", erased.ID.Value).Scan(&rows)
	if rows != 0 {
		t.Errorf("%d rows were written for a deleted import", rows)
	}
}
