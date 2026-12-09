package testsupport

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryTags implements repository.ITagRepository, including the unique name per user
// (ignoring case) among live tags.
type InMemoryTags struct{ Table[entity.Tag] }

func ownedTag(userID, id valueobject.ID) func(entity.Tag) bool {
	return func(t entity.Tag) bool { return t.ID == id && t.UserID == userID }
}

var errTagConflict = fmt.Errorf("%w: you already have a tag with this name", domainerr.ErrConflict)

func (r *InMemoryTags) nameTaken(t entity.Tag) bool {
	return len(r.live(func(o entity.Tag) bool {
		return o.ID != t.ID && o.UserID == t.UserID && strings.EqualFold(o.Name, t.Name)
	})) > 0
}

// Create implements repository.ITagRepository.
func (r *InMemoryTags) Create(ctx context.Context, t entity.Tag) error {
	if r.nameTaken(t) {
		return errTagConflict
	}
	r.insert(ctx, t)
	return nil
}

// FindByID implements repository.ITagRepository.
func (r *InMemoryTags) FindByID(_ context.Context, userID, id valueobject.ID) (entity.Tag, error) {
	if t, ok := r.first(ownedTag(userID, id)); ok {
		return t, nil
	}
	return entity.Tag{}, notFound("tag")
}

// FindByIDs implements repository.ITagRepository.
func (r *InMemoryTags) FindByIDs(_ context.Context, userID valueobject.ID, ids []valueobject.ID) ([]entity.Tag, error) {
	return sortTags(r.live(func(t entity.Tag) bool { return t.UserID == userID && slices.Contains(ids, t.ID) })), nil
}

// ListByUser implements repository.ITagRepository.
func (r *InMemoryTags) ListByUser(_ context.Context, userID valueobject.ID, f repository.TagFilter, page repository.Page) (repository.Paged[entity.Tag], error) {
	tags := r.live(func(t entity.Tag) bool {
		return t.UserID == userID && (f.IsPerson == nil || t.IsPerson == *f.IsPerson)
	})
	return pageOf(sortTags(tags), page), nil
}

func sortTags(tags []entity.Tag) []entity.Tag {
	slices.SortStableFunc(tags, func(a, b entity.Tag) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return tags
}

// Update implements repository.ITagRepository.
func (r *InMemoryTags) Update(_ context.Context, t entity.Tag) error {
	if r.nameTaken(t) {
		return errTagConflict
	}
	return found(r.replace(ownedTag(t.UserID, t.ID), func(v *entity.Tag) { *v = t }), "tag")
}

// SoftDelete implements repository.ITagRepository.
func (r *InMemoryTags) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	return found(r.softDelete(ctx, ownedTag(userID, id)), "tag")
}

// InMemoryTagRules implements repository.ITagRuleRepository.
type InMemoryTagRules struct{ Table[entity.TagRule] }

func ownedRule(userID, id valueobject.ID) func(entity.TagRule) bool {
	return func(r entity.TagRule) bool { return r.ID == id && r.UserID == userID }
}

func sortRules(rules []entity.TagRule) []entity.TagRule {
	slices.SortStableFunc(rules, func(a, b entity.TagRule) int {
		switch {
		case a.Before(b):
			return -1
		case b.Before(a):
			return 1
		}
		return 0
	})
	return rules
}

// Create implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) Create(ctx context.Context, rule entity.TagRule) error {
	r.insert(ctx, rule)
	return nil
}

// FindByID implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) FindByID(_ context.Context, userID, id valueobject.ID) (entity.TagRule, error) {
	if rule, ok := r.first(ownedRule(userID, id)); ok {
		return rule, nil
	}
	return entity.TagRule{}, notFound("tag rule")
}

// ListByUser implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) ListByUser(_ context.Context, userID valueobject.ID, page repository.Page) (repository.Paged[entity.TagRule], error) {
	return pageOf(sortRules(r.live(func(x entity.TagRule) bool { return x.UserID == userID })), page), nil
}

// ListEnabled implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) ListEnabled(_ context.Context, userID valueobject.ID) ([]entity.TagRule, error) {
	return sortRules(r.live(func(x entity.TagRule) bool { return x.UserID == userID && x.Enabled })), nil
}

// ListByTag implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) ListByTag(_ context.Context, userID, tagID valueobject.ID) ([]entity.TagRule, error) {
	return sortRules(r.live(func(x entity.TagRule) bool {
		return x.UserID == userID && slices.ContainsFunc(x.Actions, func(a entity.RuleAction) bool { return a.TagID == tagID })
	})), nil
}

// Update implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) Update(_ context.Context, rule entity.TagRule) error {
	return found(r.replace(ownedRule(rule.UserID, rule.ID), func(v *entity.TagRule) { *v = rule }), "tag rule")
}

// SoftDelete implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	return found(r.softDelete(ctx, ownedRule(userID, id)), "tag rule")
}

// DeleteByBankAccount implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) DeleteByBankAccount(ctx context.Context, userID, accountID valueobject.ID) ([]valueobject.ID, error) {
	return r.deleteWhere(ctx, func(x entity.TagRule) bool {
		return x.UserID == userID && x.Conditions.BankAccountID != nil && *x.Conditions.BankAccountID == accountID
	}), nil
}

// DeleteByCard implements repository.ITagRuleRepository.
func (r *InMemoryTagRules) DeleteByCard(ctx context.Context, userID, cardID valueobject.ID) ([]valueobject.ID, error) {
	return r.deleteWhere(ctx, func(x entity.TagRule) bool {
		return x.UserID == userID && x.Conditions.CardID != nil && *x.Conditions.CardID == cardID
	}), nil
}

func (r *InMemoryTagRules) deleteWhere(ctx context.Context, keep func(entity.TagRule) bool) []valueobject.ID {
	var ids []valueobject.ID
	for _, rule := range r.live(keep) {
		ids = append(ids, rule.ID)
	}
	r.softDelete(ctx, keep)
	return ids
}

// TagAssignmentRow is a stored assignment; Dismissed marks one the user removed by hand.
type TagAssignmentRow struct {
	entity.TagAssignment
	Dismissed bool
}

// InMemoryTagAssignments implements repository.ITagAssignmentRepository.
type InMemoryTagAssignments struct{ Table[TagAssignmentRow] }

func ofItems(userID valueobject.ID, kind valueobject.TaggedKind, ids []valueobject.ID) func(TagAssignmentRow) bool {
	return func(a TagAssignmentRow) bool {
		return a.UserID == userID && a.Kind == kind && slices.Contains(ids, a.ItemID)
	}
}

func assignments(rows []TagAssignmentRow) []entity.TagAssignment {
	out := make([]entity.TagAssignment, len(rows))
	for i, r := range rows {
		out[i] = r.TagAssignment
	}
	return out
}

// ListByItems implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) ListByItems(_ context.Context, userID valueobject.ID, kind valueobject.TaggedKind, ids []valueobject.ID) ([]entity.TagAssignment, error) {
	return assignments(r.live(ofItems(userID, kind, ids))), nil
}

// ListByTags implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) ListByTags(_ context.Context, userID valueobject.ID, tagIDs []valueobject.ID) ([]entity.TagAssignment, error) {
	return assignments(r.live(func(a TagAssignmentRow) bool {
		return a.UserID == userID && slices.Contains(tagIDs, a.TagID)
	})), nil
}

// ListDismissed implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) ListDismissed(_ context.Context, userID valueobject.ID, kind valueobject.TaggedKind, ids []valueobject.ID) ([]entity.TagAssignment, error) {
	of := ofItems(userID, kind, ids)
	return assignments(r.Deleted(func(a TagAssignmentRow) bool { return a.Dismissed && of(a) })), nil
}

// samePair matches the rows of the same user, item and tag as a.
func samePair(a entity.TagAssignment) func(TagAssignmentRow) bool {
	return func(o TagAssignmentRow) bool {
		return o.UserID == a.UserID && o.Kind == a.Kind && o.ItemID == a.ItemID && o.TagID == a.TagID
	}
}

// Create implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) Create(ctx context.Context, as []entity.TagAssignment) error {
	for _, a := range as {
		if len(r.live(samePair(a))) > 0 {
			return fmt.Errorf("%w: the item already has this tag", domainerr.ErrConflict)
		}
	}
	r.mu.Lock()
	for _, row := range r.Rows {
		for _, a := range as {
			if row.Deleted && samePair(a)(row.Value) {
				row.Value.Dismissed = false
			}
		}
	}
	r.mu.Unlock()
	for _, a := range as {
		r.insert(ctx, TagAssignmentRow{TagAssignment: a})
	}
	return nil
}

// Update implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) Update(_ context.Context, a entity.TagAssignment) error {
	return found(r.replace(func(o TagAssignmentRow) bool { return o.ID == a.ID && o.UserID == a.UserID },
		func(v *TagAssignmentRow) { v.TagAssignment = a }), "tag assignment")
}

// Remove implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) Remove(ctx context.Context, userID valueobject.ID, ids []valueobject.ID, dismiss bool) error {
	keep := func(a TagAssignmentRow) bool { return a.UserID == userID && slices.Contains(ids, a.ID) }
	r.replace(keep, func(v *TagAssignmentRow) { v.Dismissed = dismiss })
	r.softDelete(ctx, keep)
	return nil
}

// DetachRules implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) DetachRules(_ context.Context, userID valueobject.ID, ruleIDs []valueobject.ID) (int64, error) {
	return int64(r.replace(func(a TagAssignmentRow) bool {
		return a.UserID == userID && a.Source == valueobject.TagRule && a.RuleID != nil && slices.Contains(ruleIDs, *a.RuleID)
	}, func(v *TagAssignmentRow) { v.Source, v.RuleID = valueobject.TagManual, nil })), nil
}

// DeleteByItems implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) DeleteByItems(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, ids []valueobject.ID) error {
	r.softDelete(ctx, ofItems(userID, kind, ids))
	return nil
}

// DeleteByTag implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) DeleteByTag(ctx context.Context, userID, tagID valueobject.ID) error {
	r.softDelete(ctx, func(a TagAssignmentRow) bool { return a.UserID == userID && a.TagID == tagID })
	return nil
}

// ItemsWithTags implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) ItemsWithTags(_ context.Context, userID valueobject.ID, kind valueobject.TaggedKind, sel repository.TagSelection) ([]valueobject.ID, error) {
	tagsOf := map[valueobject.ID]map[valueobject.ID]bool{}
	var order []valueobject.ID
	for _, a := range r.live(func(a TagAssignmentRow) bool {
		return a.UserID == userID && a.Kind == kind && slices.Contains(sel.TagIDs, a.TagID)
	}) {
		if tagsOf[a.ItemID] == nil {
			tagsOf[a.ItemID] = map[valueobject.ID]bool{}
			order = append(order, a.ItemID)
		}
		tagsOf[a.ItemID][a.TagID] = true
	}
	want := map[valueobject.ID]bool{}
	for _, id := range sel.TagIDs {
		want[id] = true
	}
	var out []valueobject.ID
	for _, item := range order {
		if sel.Match != valueobject.MatchAllTags || len(tagsOf[item]) == len(want) {
			out = append(out, item)
		}
	}
	return out, nil
}

// CountShares implements repository.ITagAssignmentRepository.
func (r *InMemoryTagAssignments) CountShares(_ context.Context, userID, tagID valueobject.ID) (int64, error) {
	return int64(len(r.live(func(a TagAssignmentRow) bool {
		return a.UserID == userID && a.TagID == tagID && a.Share != nil
	}))), nil
}
