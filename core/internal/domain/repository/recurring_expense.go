package repository

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IRecurringExpenseRepository persists recurring expense series segments.
type IRecurringExpenseRepository interface {
	Create(ctx context.Context, expense entity.RecurringExpense) error
	FindByID(ctx context.Context, userID, id valueobject.ID) (entity.RecurringExpense, error)
	// ListInRange returns the segments active at some point between from and to.
	ListInRange(ctx context.Context, userID valueobject.ID, from, to time.Time) ([]entity.RecurringExpense, error)
	// ListBySeries returns every live segment of a series, oldest first.
	ListBySeries(ctx context.Context, userID, seriesID valueobject.ID) ([]entity.RecurringExpense, error)
	Update(ctx context.Context, expense entity.RecurringExpense) error
	// SoftDeleteSeries deletes every segment of the series.
	SoftDeleteSeries(ctx context.Context, userID, seriesID valueobject.ID) error
	// CountByBankAccount counts the live segments charged to the account.
	CountByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) (int64, error)
}
