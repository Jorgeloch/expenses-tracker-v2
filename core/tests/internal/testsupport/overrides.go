package testsupport

import (
	"context"
	"slices"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryOverrides implements repository.IOccurrenceOverrideRepository.
type InMemoryOverrides struct {
	Table[entity.OccurrenceOverride]
}

func overrideOf(kind entity.OverrideParentKind, parentID valueobject.ID, date time.Time) func(entity.OccurrenceOverride) bool {
	return func(o entity.OccurrenceOverride) bool {
		return o.ParentKind == kind && o.ParentID == parentID && o.Date.Equal(date)
	}
}

// Save implements repository.IOccurrenceOverrideRepository.
func (r *InMemoryOverrides) Save(ctx context.Context, o entity.OccurrenceOverride) error {
	n := r.replace(overrideOf(o.ParentKind, o.ParentID, o.Date), func(v *entity.OccurrenceOverride) {
		v.Amount, v.Skipped = o.Amount, o.Skipped
	})
	if n == 0 {
		r.insert(ctx, o)
	}
	return nil
}

// ListByParents implements repository.IOccurrenceOverrideRepository.
func (r *InMemoryOverrides) ListByParents(_ context.Context, kind entity.OverrideParentKind, parentIDs []valueobject.ID) ([]entity.OccurrenceOverride, error) {
	return r.live(func(o entity.OccurrenceOverride) bool {
		return o.ParentKind == kind && slices.Contains(parentIDs, o.ParentID)
	}), nil
}

// Delete implements repository.IOccurrenceOverrideRepository.
func (r *InMemoryOverrides) Delete(ctx context.Context, kind entity.OverrideParentKind, parentID valueobject.ID, date time.Time) error {
	return found(r.softDelete(ctx, overrideOf(kind, parentID, date)), "occurrence override")
}

// Move implements repository.IOccurrenceOverrideRepository.
func (r *InMemoryOverrides) Move(_ context.Context, kind entity.OverrideParentKind, fromParent, toParent valueobject.ID, from time.Time) error {
	r.replace(func(o entity.OccurrenceOverride) bool {
		return o.ParentKind == kind && o.ParentID == fromParent && !o.Date.Before(from)
	}, func(o *entity.OccurrenceOverride) { o.ParentID = toParent })
	return nil
}

// DeleteByParents implements repository.IOccurrenceOverrideRepository.
func (r *InMemoryOverrides) DeleteByParents(ctx context.Context, kind entity.OverrideParentKind, parentIDs []valueobject.ID) error {
	r.softDelete(ctx, func(o entity.OccurrenceOverride) bool {
		return o.ParentKind == kind && slices.Contains(parentIDs, o.ParentID)
	})
	return nil
}
