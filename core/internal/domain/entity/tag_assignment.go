package entity

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// TagAssignment puts a tag on an item: an expense (ItemID is its ID) or a series of
// incomes or recurring expenses (ItemID is the SeriesID, so every segment shares it).
//
// MANUAL assignments come from the user and RULE ones from a tag rule (RuleID). Share is
// only set for a person tag on an expense kind; nil means the person owes the whole amount.
type TagAssignment struct {
	ID     valueobject.ID
	UserID valueobject.ID
	Kind   valueobject.TaggedKind
	ItemID valueobject.ID
	TagID  valueobject.ID
	Source valueobject.TagSource
	RuleID *valueobject.ID
	Share  *valueobject.Share
}

// NewTagAssignment builds an assignment with a fresh ID. ValidateAssignments
// (domain/service) checks it against the item and its other tags.
func NewTagAssignment(userID valueobject.ID, kind valueobject.TaggedKind, itemID, tagID valueobject.ID, source valueobject.TagSource, ruleID *valueobject.ID, share *valueobject.Share) (TagAssignment, error) {
	id, err := valueobject.GenerateID()
	if err != nil {
		return TagAssignment{}, err
	}
	return TagAssignment{ID: id, UserID: userID, Kind: kind, ItemID: itemID, TagID: tagID, Source: source, RuleID: ruleID, Share: share}, nil
}
