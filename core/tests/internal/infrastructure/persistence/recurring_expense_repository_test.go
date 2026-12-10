package persistence_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestRecurringExpenseRepository(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.RecurringExpenseRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a := storedAccount(t, db, ctx, me)

	end := day(2026, 12, 15)
	rule, _ := valueobject.NewRecurrence(valueobject.Monthly, 1, day(2026, 1, 15), &end)
	sub, _ := entity.NewRecurringExpense(me.ID, "Streaming", valueobject.NewMoney(3990), rule, entity.RecurringExpenseCharge{Account: &a})
	if err := repo.Create(ctx, sub); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.FindByID(ctx, me.ID, sub.ID)
	if err != nil || *got.BankAccountID != a.ID || got.CardID != nil || *got.Recurrence.End != end {
		t.Fatalf("FindByID = %+v, %v", got, err)
	}
	if n, _ := repo.CountByBankAccount(ctx, me.ID, a.ID); n != 1 {
		t.Errorf("CountByBankAccount = %d", n)
	}
	if after, _ := repo.ListInRange(ctx, me.ID, day(2027, 1, 1), day(2027, 12, 31)); len(after) != 0 {
		t.Errorf("an ended series must not be active after its end, got %d", len(after))
	}

	// Moving it off the card bill clears both references.
	got.BankAccountID = nil
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if again, _ := repo.FindByID(ctx, me.ID, sub.ID); again.BankAccountID != nil {
		t.Errorf("bank account not cleared: %+v", again)
	}
}
