package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// TagFilter narrows ITagRepository.ListByUser. Nil fields don't filter.
type TagFilter struct {
	IsPerson *bool
}

// ITagRepository persists the user's tags. Names are unique per user, ignoring case
// (ErrConflict).
type ITagRepository interface {
	Create(ctx context.Context, tag entity.Tag) error
	FindByID(ctx context.Context, userID, id valueobject.ID) (entity.Tag, error)
	// FindByIDs returns the live tags among ids; unknown IDs are left out.
	FindByIDs(ctx context.Context, userID valueobject.ID, ids []valueobject.ID) ([]entity.Tag, error)
	// ListByUser returns a page of the user's tags, by name.
	ListByUser(ctx context.Context, userID valueobject.ID, filter TagFilter, page Page) (Paged[entity.Tag], error)
	Update(ctx context.Context, tag entity.Tag) error
	SoftDelete(ctx context.Context, userID, id valueobject.ID) error
}
