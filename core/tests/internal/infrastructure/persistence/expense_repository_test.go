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
	list, _ := repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{From: &from, To: &to})
	if len(list) != 1 || list[0].Expense.ID != credit.ID {
		t.Errorf("date filter = %+v", list)
	}
	list, _ = repo.ListByUser(ctx, me.ID, repository.ExpenseFilter{})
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
