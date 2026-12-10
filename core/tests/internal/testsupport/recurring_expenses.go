package testsupport

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryRecurringExpenses implements repository.IRecurringExpenseRepository.
type InMemoryRecurringExpenses struct{ Table[entity.RecurringExpense] }

func ownedRecurringExpense(userID, id valueobject.ID) func(entity.RecurringExpense) bool {
	return func(e entity.RecurringExpense) bool { return e.ID == id && e.UserID == userID }
}

// Create implements repository.IRecurringExpenseRepository.
func (r *InMemoryRecurringExpenses) Create(ctx context.Context, e entity.RecurringExpense) error {
	r.insert(ctx, e)
	return nil
}

// FindByID implements repository.IRecurringExpenseRepository.
func (r *InMemoryRecurringExpenses) FindByID(_ context.Context, userID, id valueobject.ID) (entity.RecurringExpense, error) {
	if e, ok := r.first(ownedRecurringExpense(userID, id)); ok {
		return e, nil
	}
	return entity.RecurringExpense{}, notFound("recurring expense")
}

// ListInRange implements repository.IRecurringExpenseRepository.
func (r *InMemoryRecurringExpenses) ListInRange(_ context.Context, userID valueobject.ID, from, to time.Time) ([]entity.RecurringExpense, error) {
	return r.live(func(e entity.RecurringExpense) bool { return e.UserID == userID && ruleActive(e.Recurrence, from, to) }), nil
}

// ListBySeries implements repository.IRecurringExpenseRepository.
func (r *InMemoryRecurringExpenses) ListBySeries(_ context.Context, userID, seriesID valueobject.ID) ([]entity.RecurringExpense, error) {
	return r.live(func(e entity.RecurringExpense) bool { return e.UserID == userID && e.SeriesID == seriesID }), nil
}

// Update implements repository.IRecurringExpenseRepository.
func (r *InMemoryRecurringExpenses) Update(_ context.Context, e entity.RecurringExpense) error {
	return found(r.replace(ownedRecurringExpense(e.UserID, e.ID), func(v *entity.RecurringExpense) { *v = e }), "recurring expense")
}

// SoftDeleteSeries implements repository.IRecurringExpenseRepository.
func (r *InMemoryRecurringExpenses) SoftDeleteSeries(ctx context.Context, userID, seriesID valueobject.ID) error {
	return found(r.softDelete(ctx, func(e entity.RecurringExpense) bool { return e.UserID == userID && e.SeriesID == seriesID }), "recurring expense")
}

// CountByBankAccount implements repository.IRecurringExpenseRepository.
func (r *InMemoryRecurringExpenses) CountByBankAccount(_ context.Context, userID, accountID valueobject.ID) (int64, error) {
	return int64(len(r.live(func(e entity.RecurringExpense) bool {
		return e.UserID == userID && e.BankAccountID != nil && *e.BankAccountID == accountID
	}))), nil
}
