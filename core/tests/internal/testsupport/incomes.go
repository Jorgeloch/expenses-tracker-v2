package testsupport

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryIncomes implements repository.IIncomeRepository.
type InMemoryIncomes struct{ Table[entity.Income] }

func ownedIncome(userID, id valueobject.ID) func(entity.Income) bool {
	return func(i entity.Income) bool { return i.ID == id && i.UserID == userID }
}

// ruleActive reports whether a rule is active at some point in [from, to].
func ruleActive(r valueobject.Recurrence, from, to time.Time) bool {
	return !r.Start.After(to) && (r.End == nil || !r.End.Before(from))
}

// Create implements repository.IIncomeRepository.
func (r *InMemoryIncomes) Create(ctx context.Context, i entity.Income) error {
	r.insert(ctx, i)
	return nil
}

// FindByID implements repository.IIncomeRepository.
func (r *InMemoryIncomes) FindByID(_ context.Context, userID, id valueobject.ID) (entity.Income, error) {
	if i, ok := r.first(ownedIncome(userID, id)); ok {
		return i, nil
	}
	return entity.Income{}, notFound("income")
}

// ListInRange implements repository.IIncomeRepository.
func (r *InMemoryIncomes) ListInRange(_ context.Context, userID valueobject.ID, from, to time.Time) ([]entity.Income, error) {
	return r.live(func(i entity.Income) bool {
		if i.UserID != userID {
			return false
		}
		if i.IsRecurring {
			return ruleActive(*i.Recurrence, from, to)
		}
		return !i.Date.Before(from) && !i.Date.After(to)
	}), nil
}

// ListBySeries implements repository.IIncomeRepository.
func (r *InMemoryIncomes) ListBySeries(_ context.Context, userID, seriesID valueobject.ID) ([]entity.Income, error) {
	return r.live(func(i entity.Income) bool { return i.UserID == userID && i.SeriesID == seriesID }), nil
}

// Update implements repository.IIncomeRepository.
func (r *InMemoryIncomes) Update(_ context.Context, i entity.Income) error {
	return found(r.replace(ownedIncome(i.UserID, i.ID), func(v *entity.Income) { *v = i }), "income")
}

// SoftDeleteSeries implements repository.IIncomeRepository.
func (r *InMemoryIncomes) SoftDeleteSeries(ctx context.Context, userID, seriesID valueobject.ID) error {
	return found(r.softDelete(ctx, func(i entity.Income) bool { return i.UserID == userID && i.SeriesID == seriesID }), "income")
}
