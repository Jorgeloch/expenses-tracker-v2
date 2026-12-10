package repository

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IIncomeRepository persists incomes (standalone ones and recurring series segments).
type IIncomeRepository interface {
	Create(ctx context.Context, income entity.Income) error
	FindByID(ctx context.Context, userID, id valueobject.ID) (entity.Income, error)
	// ListInRange returns the standalone incomes dated between from and to, and the
	// recurring segments active at some point in that range (start ≤ to and no end or
	// end ≥ from). Occurrences are expanded by the caller.
	ListInRange(ctx context.Context, userID valueobject.ID, from, to time.Time) ([]entity.Income, error)
	// ListBySeries returns every live segment of a series, oldest first.
	ListBySeries(ctx context.Context, userID, seriesID valueobject.ID) ([]entity.Income, error)
	Update(ctx context.Context, income entity.Income) error
	// SoftDeleteSeries deletes every segment of the series.
	SoftDeleteSeries(ctx context.Context, userID, seriesID valueobject.ID) error
}
