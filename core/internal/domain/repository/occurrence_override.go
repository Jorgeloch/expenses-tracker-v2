package repository

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IOccurrenceOverrideRepository persists overrides of single occurrences. Ownership is
// checked by the caller, which loads the parent income or expense for the user first.
type IOccurrenceOverrideRepository interface {
	// Save creates the override, or replaces the live one of the same parent and date.
	Save(ctx context.Context, override entity.OccurrenceOverride) error
	// ListByParents returns the live overrides of the given parents.
	ListByParents(ctx context.Context, kind entity.OverrideParentKind, parentIDs []valueobject.ID) ([]entity.OccurrenceOverride, error)
	// Delete removes the override of the parent's occurrence on date; ErrNotFound if none.
	Delete(ctx context.Context, kind entity.OverrideParentKind, parentID valueobject.ID, date time.Time) error
	// Move re-assigns the overrides dated on or after from to another parent (series split).
	Move(ctx context.Context, kind entity.OverrideParentKind, fromParent, toParent valueobject.ID, from time.Time) error
	// DeleteByParents removes every override of the given parents (series delete).
	DeleteByParents(ctx context.Context, kind entity.OverrideParentKind, parentIDs []valueobject.ID) error
}
