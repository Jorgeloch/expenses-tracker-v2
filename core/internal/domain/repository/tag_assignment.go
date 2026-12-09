package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// TagSelection selects items by their tags: with any of TagIDs, or with all of them.
type TagSelection struct {
	TagIDs []valueobject.ID
	Match  valueobject.TagMatch
}

// ITagAssignmentRepository persists the tags on items. Items are expenses (by ID) and
// income or recurring expense series (by series ID).
//
// A tag the user removes by hand is soft-deleted as *dismissed*, so applying the rules
// doesn't add it back; adding it by hand again clears the dismissal.
type ITagAssignmentRepository interface {
	// ListByItems returns the live assignments of the items.
	ListByItems(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, itemIDs []valueobject.ID) ([]entity.TagAssignment, error)
	// ListByTags returns the live assignments of the tags, of every kind; no tags, nothing.
	ListByTags(ctx context.Context, userID valueobject.ID, tagIDs []valueobject.ID) ([]entity.TagAssignment, error)
	// ListDismissed returns the assignments the user removed from the items by hand.
	ListDismissed(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, itemIDs []valueobject.ID) ([]entity.TagAssignment, error)
	// Create stores the assignments and clears the dismissal of the same (item, tag) pairs.
	// All the assignments belong to one user.
	Create(ctx context.Context, assignments []entity.TagAssignment) error
	// Update saves an assignment's source, rule and share.
	Update(ctx context.Context, assignment entity.TagAssignment) error
	// Remove soft-deletes the assignments; dismiss marks them as removed by the user.
	Remove(ctx context.Context, userID valueobject.ID, ids []valueobject.ID, dismiss bool) error
	// DetachRules turns the live RULE assignments of the rules into MANUAL ones (rule
	// cleared, share kept), because the rules were deleted; it returns how many changed.
	DetachRules(ctx context.Context, userID valueobject.ID, ruleIDs []valueobject.ID) (int64, error)
	// DeleteByItems soft-deletes every assignment of the items (the items are being deleted).
	DeleteByItems(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, itemIDs []valueobject.ID) error
	// DeleteByTag soft-deletes every assignment of the tag.
	DeleteByTag(ctx context.Context, userID, tagID valueobject.ID) error
	// ItemsWithTags returns the IDs of the items of kind the selection matches.
	ItemsWithTags(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, sel TagSelection) ([]valueobject.ID, error)
	// CountShares counts the live assignments of the tag that carry a share.
	CountShares(ctx context.Context, userID, tagID valueobject.ID) (int64, error)
}
