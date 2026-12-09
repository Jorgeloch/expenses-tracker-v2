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
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestExpenseRepositoryWithInstallments(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.ExpenseRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)
	c, _ := entity.NewCard(a, "9420", "")
	_ = persistence.CardRepository{DB: db}.Create(ctx, c)

	credit, _ := entity.NewCreditExpense(a, &c, entity.ExpenseDetails{Description: "Notebook", Amount: valueobject.NewMoney(10000), Date: day(2026, 11, 20)}, 3)
	installments, _ := service.GenerateInstallments(credit, a)
	if err := repo.Create(ctx, credit, installments); err != nil {
		t.Fatalf("Create credit: %v", err)
	}
	cash, _ := entity.NewCashExpense(me.ID, entity.ExpenseDetails{Description: "Market", Amount: valueobject.NewMoney(5010), Date: day(2026, 10, 2)})
	if err := repo.Create(ctx, cash, nil); err != nil {
		t.Fatalf("Create cash: %v", err)
	}

	got, err := repo.FindByID(ctx, me.ID, credit.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if !reflect.DeepEqual(got.Expense, credit) {
		t.Errorf("round trip changed the expense:\n got %+v\nwant %+v", got.Expense, credit)
	}
	if len(got.Installments) != 3 || got.Installments[0] != installments[0] || got.Installments[2].Competence.String() != "2027-02" {
		t.Errorf("installments = %+v", got.Installments)
	}

	from, to := day(2026, 11, 1), day(2026, 11, 30)
	list, _ := ts.Rows(repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{From: &from, To: &to}, repository.All))
	if len(list) != 1 || list[0].Expense.ID != credit.ID {
		t.Errorf("date filter = %+v", list)
	}
	list, _ = ts.Rows(repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{}, repository.All))
	if len(list) != 2 || list[0].Expense.ID != credit.ID {
		t.Errorf("all, newest first = %d", len(list))
	}
	if n, _ := repo.CountByBankAccount(ctx, me.ID, a.ID); n != 1 {
		t.Errorf("CountByBankAccount = %d, want 1", n)
	}

	if err := repo.SoftDelete(ctx, me.ID, credit.ID); err != nil {
		t.Fatalf("SoftDelete: %v", err)
	}
	if _, err := repo.FindByID(ctx, me.ID, credit.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleted expense still visible: %v", err)
	}
	var live int64
	db.Raw("SELECT count(*) FROM installments WHERE expense_id = ? AND deleted_at IS NULL", credit.ID.Value).Scan(&live)
	if live != 0 {
		t.Errorf("%d installments left after deleting their expense", live)
	}
}

func TestExpenseTableRejectsInvalidShapes(t *testing.T) {
	db := openTestDB(t)
	ctx, me := ownerContext(t, db, "me@example.com")
	// A cash expense pointing to an account breaks the expenses_method_shape CHECK.
	a := storedAccount(t, db, ctx, me)
	bad, _ := entity.NewCashExpense(me.ID, entity.ExpenseDetails{Description: "X", Amount: valueobject.NewMoney(1), Date: time.Now()})
	bad.BankAccountID = &a.ID
	if err := (persistence.ExpenseRepository{DB: db}).Create(ctx, bad, nil); err == nil {
		t.Error("the database must reject a cash expense with a bank account")
	}
}

func TestExpenseRepositoryPages(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.ExpenseRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)

	// Five credit purchases on Nov 1–5, in 2× each; the Nov 3 one is deleted.
	var ids []valueobject.ID
	for d := 1; d <= 5; d++ {
		e, _ := entity.NewCreditExpense(a, nil, entity.ExpenseDetails{Description: "Buy", Amount: valueobject.NewMoney(1000), Date: day(2026, 11, d)}, 2)
		ins, _ := service.GenerateInstallments(e, a)
		if err := repo.Create(ctx, e, ins); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, e.ID)
	}
	_ = repo.SoftDelete(ctx, me.ID, ids[2])

	page, err := repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{}, repository.Page{Offset: 1, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	// Newest first, without the deleted one: Nov 5, [Nov 4, Nov 2], Nov 1.
	if page.Total != 4 || len(page.Items) != 2 || page.Items[0].Expense.ID != ids[3] || page.Items[1].Expense.ID != ids[1] {
		t.Fatalf("page = total %d, %d items", page.Total, len(page.Items))
	}
	if len(page.Items[0].Installments) != 2 || page.Items[0].Installments[0].Number != 1 {
		t.Errorf("each expense of a page keeps its installments: %+v", page.Items[0].Installments)
	}

	from := day(2026, 11, 2)
	filtered, _ := repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{From: &from}, repository.Page{Offset: 0, Limit: 10})
	if filtered.Total != 3 || len(filtered.Items) != 3 {
		t.Errorf("the total counts the filtered rows: %d (%d items)", filtered.Total, len(filtered.Items))
	}
	past, _ := repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{}, repository.Page{Offset: 10, Limit: 2})
	if past.Total != 4 || len(past.Items) != 0 {
		t.Errorf("past the end = total %d, %d items", past.Total, len(past.Items))
	}
}

func TestExpenseRepositoryTagFilter(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.ExpenseRepository{DB: db}
	assignments := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a, b := storedTag(t, db, ctx, me, "a", false), storedTag(t, db, ctx, me, "b", false)

	var ids []valueobject.ID
	for i := range 5 {
		ids = append(ids, storedExpense(t, db, ctx, me, "e", day(2026, 1, 1+i)).ID)
	}
	tag := func(expense, tagID valueobject.ID) entity.TagAssignment {
		return assignment(t, me, valueobject.TaggedExpense, expense, tagID, valueobject.TagManual, nil, nil)
	}
	// ids[0], ids[1] have a; ids[1], ids[2] have b; ids[3], ids[4] have none.
	create(t, ctx, assignments, tag(ids[0], a.ID), tag(ids[1], a.ID), tag(ids[1], b.ID), tag(ids[2], b.ID))

	any := &repository.TagSelection{TagIDs: []valueobject.ID{a.ID, b.ID}, Match: valueobject.MatchAnyTag}
	all := &repository.TagSelection{TagIDs: []valueobject.ID{a.ID, b.ID}, Match: valueobject.MatchAllTags}

	got, err := repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{Tags: any}, repository.All)
	if err != nil || got.Total != 3 {
		t.Fatalf("any = %d, %v; want 3", got.Total, err)
	}
	got, _ = repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{Tags: all}, repository.All)
	if got.Total != 1 || got.Items[0].Expense.ID != ids[1] {
		t.Errorf("all = %+v", got)
	}

	// Combined with a date filter, and the total counts every match across pages.
	from := day(2026, 1, 2)
	got, _ = repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{Tags: any, From: &from}, repository.All)
	if got.Total != 2 {
		t.Errorf("any from Jan 2 = %d, want 2", got.Total)
	}
	page, err := repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{Tags: any}, repository.Page{Offset: 0, Limit: 2})
	if err != nil || page.Total != 3 || len(page.Items) != 2 {
		t.Errorf("page 1 = total %d, %d items, %v; want 3 and 2", page.Total, len(page.Items), err)
	}
	page, _ = repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{Tags: any}, repository.Page{Offset: 2, Limit: 2})
	if page.Total != 3 || len(page.Items) != 1 {
		t.Errorf("page 2 = total %d, %d items; want 3 and 1", page.Total, len(page.Items))
	}
}
