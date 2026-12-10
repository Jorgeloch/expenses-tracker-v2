package service

import (
	"slices"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// MaxItemTags caps how many tags one item can have.
const MaxItemTags = 20

// shareTotal adds up the person shares of one item with exact arithmetic (ADR 0020): a
// fixed share counts its cents, a percentage counts bps of the amount, and a person tag
// without a share counts the whole amount. No share is rounded to cents.
type shareTotal struct {
	amount     int64
	fixedCents int64
	bps        int64
}

func newShareTotal(amount valueobject.Money) *shareTotal { return &shareTotal{amount: amount.Cents} }

func (t *shareTotal) add(share *valueobject.Share) {
	switch {
	case share == nil:
		t.bps += valueobject.WholeBps
	case share.IsPercent():
		t.bps += int64(share.Bps)
	default:
		t.fixedCents += share.Amount.Cents
	}
}

// fits says whether the shares added so far are at most the amount:
// fixed*10000 + bps*amount <= amount*10000.
func (t *shareTotal) fits() bool {
	return t.fixedCents*valueobject.WholeBps+t.bps*t.amount <= t.amount*valueobject.WholeBps
}

// with reports whether the total still fits after adding share, without keeping it.
func (t *shareTotal) with(share *valueobject.Share) bool {
	next := *t
	next.add(share)
	return next.fits()
}

// ValidateAssignments checks the tags of one item: each tag at most once and known
// (present in tags), shares only for person tags on an expense kind, and the person shares
// adding up to at most amount (a person tag without a share owes the whole amount). For a
// series, amount is its latest segment's.
func ValidateAssignments(kind valueobject.TaggedKind, amount valueobject.Money, tags map[valueobject.ID]entity.Tag, assignments []entity.TagAssignment) error {
	if len(assignments) > MaxItemTags {
		return domainerr.Validation("an item has at most %d tags", MaxItemTags)
	}
	seen := map[valueobject.ID]bool{}
	owed := newShareTotal(amount)
	for _, a := range assignments {
		tag, ok := tags[a.TagID]
		if !ok {
			return domainerr.Validation("tag %s doesn't exist", a.TagID)
		}
		if seen[a.TagID] {
			return domainerr.Validation("tag %q is given more than once", tag.Name)
		}
		seen[a.TagID] = true
		if a.Share != nil && !tag.IsPerson {
			return domainerr.Validation("only person tags can have a share; %q isn't one", tag.Name)
		}
		if a.Share != nil && !kind.IsExpense() {
			return domainerr.Validation("shares are only for expenses")
		}
		if tag.IsPerson && kind.IsExpense() {
			owed.add(a.Share)
		}
	}
	if !owed.fits() {
		return domainerr.Validation("the person shares add up to more than the amount %s", amount)
	}
	return nil
}

// ValidateRuleActions checks that every tag of the actions is known (present in tags) and
// that only person tags have a share.
func ValidateRuleActions(actions []entity.RuleAction, tags map[valueobject.ID]entity.Tag) error {
	for _, a := range actions {
		tag, ok := tags[a.TagID]
		if !ok {
			return domainerr.Validation("tag %s doesn't exist", a.TagID)
		}
		if a.Share != nil && !tag.IsPerson {
			return domainerr.Validation("only person tags can have a share; %q isn't one", tag.Name)
		}
	}
	return nil
}

// RuleTag is a tag a rule gives an item.
type RuleTag struct {
	TagID  valueobject.ID
	RuleID valueobject.ID
	Share  *valueobject.Share
}

// EvaluateRules returns the tags the matching rules give the subject, in rule order
// (priority, then age). When rules give the same tag, the first one wins. Incomes get no
// shares.
func EvaluateRules(subject entity.RuleSubject, rules []entity.TagRule) []RuleTag {
	ordered := slices.Clone(rules)
	slices.SortStableFunc(ordered, func(a, b entity.TagRule) int {
		switch {
		case a.Before(b):
			return -1
		case b.Before(a):
			return 1
		default:
			return 0
		}
	})
	var out []RuleTag
	given := map[valueobject.ID]bool{}
	for _, r := range ordered {
		if !r.Matches(subject) {
			continue
		}
		for _, a := range r.Actions {
			if given[a.TagID] {
				continue
			}
			given[a.TagID] = true
			share := a.Share
			if !subject.Kind.IsExpense() {
				share = nil
			}
			out = append(out, RuleTag{TagID: a.TagID, RuleID: r.ID, Share: share})
		}
	}
	return out
}

// RuleTagsInput is one item's state for ReconcileRuleTags.
type RuleTagsInput struct {
	// Amount is the item's amount; nil for incomes, which have no shares.
	Amount *valueobject.Money
	// Persons are the IDs of the user's person tags.
	Persons map[valueobject.ID]bool
	// Current are the item's live assignments.
	Current []entity.TagAssignment
	// Wanted are the tags the rules give now (EvaluateRules).
	Wanted []RuleTag
	// Dismissed are the tags the user removed from the item by hand.
	Dismissed map[valueobject.ID]bool
}

// RuleTagChanges turn an item's rule tags into the wanted ones.
type RuleTagChanges struct {
	Add []RuleTag
	// Update are current rule assignments with their new rule and share.
	Update []entity.TagAssignment
	// Remove are rule assignments no rule gives any more.
	Remove []entity.TagAssignment
}

// IsEmpty says whether nothing changes.
func (c RuleTagChanges) IsEmpty() bool {
	return len(c.Add) == 0 && len(c.Update) == 0 && len(c.Remove) == 0
}

// ReconcileRuleTags works out how an item's rule tags change. Manual tags are never
// touched and win over a rule giving the same tag; tags the user dismissed aren't added
// back. A wanted person tag whose share would take the item's person shares above its
// amount is left out (rules are taken in order, so the higher priority keeps its share),
// and so is any new tag beyond MaxItemTags live tags.
func ReconcileRuleTags(in RuleTagsInput) RuleTagChanges {
	manual := map[valueobject.ID]bool{}
	fromRule := map[valueobject.ID]entity.TagAssignment{}
	var owed *shareTotal
	if in.Amount != nil {
		owed = newShareTotal(*in.Amount)
	}
	for _, a := range in.Current {
		if a.Source == valueobject.TagManual {
			manual[a.TagID] = true
			if owed != nil && in.Persons[a.TagID] {
				owed.add(a.Share)
			}
		} else {
			fromRule[a.TagID] = a
		}
	}

	// Live tags the item will have: the manual ones plus the rule tags it keeps. Rules stop
	// adding at MaxItemTags, like an overflowing share, so the item stays one that setting
	// its tags again (or changing its amount) accepts.
	live := len(manual)
	for _, w := range in.Wanted {
		if _, ok := fromRule[w.TagID]; ok && !manual[w.TagID] && !in.Dismissed[w.TagID] {
			live++
		}
	}

	var out RuleTagChanges
	kept := map[valueobject.ID]bool{}
	for _, w := range in.Wanted {
		if manual[w.TagID] || in.Dismissed[w.TagID] {
			continue
		}
		if _, exists := fromRule[w.TagID]; !exists && live >= MaxItemTags {
			continue
		}
		if owed != nil && in.Persons[w.TagID] {
			if !owed.with(w.Share) {
				continue
			}
			owed.add(w.Share)
		}
		kept[w.TagID] = true
		current, ok := fromRule[w.TagID]
		switch {
		case !ok:
			live++
			out.Add = append(out.Add, w)
		case current.RuleID == nil || *current.RuleID != w.RuleID || !valueobject.SameShare(current.Share, w.Share):
			ruleID := w.RuleID
			current.RuleID, current.Share = &ruleID, w.Share
			out.Update = append(out.Update, current)
		}
	}
	for _, a := range in.Current {
		if a.Source == valueobject.TagRule && !kept[a.TagID] {
			out.Remove = append(out.Remove, a)
		}
	}
	return out
}
