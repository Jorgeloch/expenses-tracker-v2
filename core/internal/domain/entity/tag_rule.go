package entity

import (
	"bytes"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

const (
	// MaxRuleNameLength caps tag rule names.
	MaxRuleNameLength = 100
	// MaxRuleActions caps how many tags one rule gives.
	MaxRuleActions = 20
)

// RuleConditions say which items a rule matches. Every condition given must hold, and at
// least one is required. A card condition needs the card's account.
type RuleConditions struct {
	BankAccountID *valueobject.ID
	CardID        *valueobject.ID
	Description   *valueobject.DescriptionCondition
}

// RuleAction is a tag a rule gives, with an optional person share.
type RuleAction struct {
	TagID valueobject.ID
	Share *valueobject.Share
}

// TagRule adds tags to the items it matches ("card 9420 + description contains ifood →
// Luiza, 50%"). Rules run when an item is created, in the invoice import preview, and when
// the user applies them. When two rules give the same tag, the lower Priority wins.
type TagRule struct {
	ID         valueobject.ID
	UserID     valueobject.ID
	Name       string
	Priority   int
	Enabled    bool
	AppliesTo  valueobject.RuleTarget
	Conditions RuleConditions
	Actions    []RuleAction
}

// TagRuleDetails are a rule's fields; on Change, nil fields are kept.
type TagRuleDetails struct {
	Name       *string
	Priority   *int
	Enabled    *bool
	AppliesTo  *valueobject.RuleTarget
	Conditions *RuleConditions
	Actions    *[]RuleAction
}

// NewTagRule validates and builds a rule with a fresh ID; it is enabled unless d says
// otherwise, and applies to ANY kind unless set.
func NewTagRule(userID valueobject.ID, d TagRuleDetails) (TagRule, error) {
	r := TagRule{UserID: userID, Enabled: true, AppliesTo: valueobject.RuleOnAny}
	if err := r.Change(d); err != nil {
		return TagRule{}, err
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return TagRule{}, err
	}
	r.ID = id
	return r, nil
}

// Change applies the changes, keeping the rule unchanged if any of them is invalid.
func (r *TagRule) Change(d TagRuleDetails) error {
	changed := *r
	if d.Name != nil {
		changed.Name = strings.TrimSpace(*d.Name)
	}
	if d.Priority != nil {
		changed.Priority = *d.Priority
	}
	if d.Enabled != nil {
		changed.Enabled = *d.Enabled
	}
	if d.AppliesTo != nil {
		changed.AppliesTo = *d.AppliesTo
	}
	if d.Conditions != nil {
		changed.Conditions = *d.Conditions
	}
	if d.Actions != nil {
		changed.Actions = append([]RuleAction(nil), (*d.Actions)...)
	}
	if err := changed.validate(); err != nil {
		return err
	}
	*r = changed
	return nil
}

// RemoveTag drops the actions giving tagID; a rule left with no actions is disabled.
func (r *TagRule) RemoveTag(tagID valueobject.ID) {
	kept := r.Actions[:0:0]
	for _, a := range r.Actions {
		if a.TagID != tagID {
			kept = append(kept, a)
		}
	}
	r.Actions = kept
	if len(kept) == 0 {
		r.Enabled = false
	}
}

// RuleSubject is what a rule looks at in an item.
type RuleSubject struct {
	Kind          valueobject.TaggedKind
	BankAccountID *valueobject.ID
	CardID        *valueobject.ID
	Description   string
}

// Matches says whether the rule is enabled and its conditions hold for the subject.
func (r TagRule) Matches(s RuleSubject) bool {
	c := r.Conditions
	switch {
	case !r.Enabled || !r.AppliesTo.Includes(s.Kind):
		return false
	case c.BankAccountID != nil && (s.BankAccountID == nil || *s.BankAccountID != *c.BankAccountID):
		return false
	case c.CardID != nil && (s.CardID == nil || *s.CardID != *c.CardID):
		return false
	case c.Description != nil && !c.Description.Matches(s.Description):
		return false
	default:
		return true
	}
}

// Before orders rules by priority; a tie goes to the older rule (IDs are time-ordered).
func (r TagRule) Before(o TagRule) bool {
	if r.Priority != o.Priority {
		return r.Priority < o.Priority
	}
	return bytes.Compare(r.ID.Value[:], o.ID.Value[:]) < 0
}

func (r TagRule) validate() error {
	c := r.Conditions
	switch {
	case r.Name == "":
		return domainerr.Validation("rule name must be provided")
	case len([]rune(r.Name)) > MaxRuleNameLength:
		return domainerr.Validation("rule name must have at most %d characters", MaxRuleNameLength)
	case r.Priority < 0:
		return domainerr.Validation("priority must not be negative")
	case c.BankAccountID == nil && c.CardID == nil && c.Description == nil:
		return domainerr.Validation("a rule needs at least one condition: bank account, card or description")
	case c.CardID != nil && c.BankAccountID == nil:
		return domainerr.Validation("a card condition needs its bank account")
	case len(r.Actions) > MaxRuleActions:
		return domainerr.Validation("a rule gives at most %d tags", MaxRuleActions)
	case r.Enabled && len(r.Actions) == 0:
		return domainerr.Validation("an enabled rule must give at least one tag")
	}
	switch r.AppliesTo {
	case valueobject.RuleOnExpense, valueobject.RuleOnRecurringExpense, valueobject.RuleOnIncome, valueobject.RuleOnAny:
	default:
		return domainerr.Validation("invalid appliesTo %q: use EXPENSE, RECURRING_EXPENSE, INCOME or ANY", r.AppliesTo)
	}
	seen := map[valueobject.ID]bool{}
	for _, a := range r.Actions {
		if seen[a.TagID] {
			return domainerr.Validation("a rule gives each tag at most once")
		}
		seen[a.TagID] = true
	}
	return nil
}
