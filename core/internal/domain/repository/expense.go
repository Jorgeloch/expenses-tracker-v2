package repository

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ExpenseWithInstallments is an expense with its installments (none for cash expenses),
// ordered by number.
type ExpenseWithInstallments struct {
	Expense      entity.Expense
	Installments []entity.Installment
}

// ExpenseFilter narrows ListByUser. Zero fields don't filter.
type ExpenseFilter struct {
	// From and To bound the purchase date, both included.
	From, To      *time.Time
	BankAccountID *valueobject.ID
	// Tags keeps the expenses with the selected tags.
	Tags *TagSelection
}

// IExpenseRepository persists one-off expenses together with their installments.
type IExpenseRepository interface {
	// Create stores the expense and its installments.
	Create(ctx context.Context, expense entity.Expense, installments []entity.Installment) error
	FindByID(ctx context.Context, userID, id valueobject.ID) (ExpenseWithInstallments, error)
	// ListByUser returns a page of the user's expenses, newest purchase first.
	ListByUser(ctx context.Context, userID valueobject.ID, filter ExpenseFilter, page Page) (Paged[ExpenseWithInstallments], error)
	// SoftDelete deletes the expense and its installments.
	SoftDelete(ctx context.Context, userID, id valueobject.ID) error
	// ListByBills returns the account's credit expenses with an installment on a bill from
	// `from` to `to` (both included), each with all its installments.
	ListByBills(ctx context.Context, userID, bankAccountID valueobject.ID, from, to valueobject.YearMonth) ([]ExpenseWithInstallments, error)
	// CountByBankAccount counts the live expenses charged to the account.
	CountByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) (int64, error)
}
