package entity

import (
	"regexp"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// MaxTagNameLength caps tag names.
const MaxTagNameLength = 50

var tagColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Tag is a free-form label of a user. Names are unique per user, ignoring case.
//
// A person tag (IsPerson) stands for someone who can owe the user money: on an expense it
// can carry a share of the amount, and incomes tagged with the person are repayments.
type Tag struct {
	ID     valueobject.ID
	UserID valueobject.ID
	Name   string
	// Color is an optional "#RRGGBB" color for the front.
	Color    string
	IsPerson bool
}

// NewTag validates and builds a tag with a fresh ID.
func NewTag(userID valueobject.ID, name, color string, isPerson bool) (Tag, error) {
	t := Tag{UserID: userID, IsPerson: isPerson}
	if err := t.Change(TagChanges{Name: &name, Color: &color}); err != nil {
		return Tag{}, err
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return Tag{}, err
	}
	t.ID = id
	return t, nil
}

// TagChanges are the editable fields; nil fields are kept.
type TagChanges struct {
	Name     *string
	Color    *string
	IsPerson *bool
}

// Change applies the changes, keeping the tag unchanged if any of them is invalid. Whether
// a person tag may stop being one depends on its shares, which the caller checks.
func (t *Tag) Change(c TagChanges) error {
	changed := *t
	if c.Name != nil {
		changed.Name = strings.Join(strings.Fields(*c.Name), " ")
	}
	if c.Color != nil {
		changed.Color = strings.ToLower(strings.TrimSpace(*c.Color))
	}
	if c.IsPerson != nil {
		changed.IsPerson = *c.IsPerson
	}
	if changed.Name == "" {
		return domainerr.Validation("tag name must be provided")
	}
	if len([]rune(changed.Name)) > MaxTagNameLength {
		return domainerr.Validation("tag name must have at most %d characters", MaxTagNameLength)
	}
	if changed.Color != "" && !tagColor.MatchString(changed.Color) {
		return domainerr.Validation("tag color must look like #1a2b3c")
	}
	*t = changed
	return nil
}
