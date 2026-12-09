package tagging

import (
	"context"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Tagger runs the tag operations on items. Callers run it inside their transaction.
type Tagger struct {
	Tags        repository.ITagRepository
	Rules       repository.ITagRuleRepository
	Assignments repository.ITagAssignmentRepository
}

// RefreshCounts says how many rule tags a refresh added, updated and removed.
type RefreshCounts struct {
	Added, Updated, Removed int
}

// TagNew gives a new item the tags of the enabled rules that match it.
func (t Tagger) TagNew(ctx context.Context, userID valueobject.ID, item Item) error {
	_, err := t.Refresh(ctx, userID, []Item{item})
	return err
}

// Refresh brings the rule tags of the items (all of one kind) in line with the user's
// enabled rules: it adds what the rules give, updates shares and removes rule tags no
// rule gives any more. Manual tags and tags the user dismissed are left alone. Callers
// with several items pass them all at once, so the rules are listed once.
func (t Tagger) Refresh(ctx context.Context, userID valueobject.ID, items []Item) (RefreshCounts, error) {
	if len(items) == 0 {
		return RefreshCounts{}, nil
	}
	rules, err := t.Rules.ListEnabled(ctx, userID)
	if err != nil {
		return RefreshCounts{}, err
	}
	return t.RefreshWith(ctx, userID, items, rules)
}

// RefreshWith is Refresh against the given rules (even an empty list) instead of the
// user's enabled ones.
func (t Tagger) RefreshWith(ctx context.Context, userID valueobject.ID, items []Item, rules []entity.TagRule) (RefreshCounts, error) {
	var counts RefreshCounts
	if len(items) == 0 {
		return counts, nil
	}
	for _, it := range items {
		if it.Kind() != items[0].Kind() {
			return counts, fmt.Errorf("tagging: refreshing items of different kinds (%s and %s)", items[0].Kind(), it.Kind())
		}
	}
	kind := items[0].Kind()
	ids := IDs(items)
	current, err := t.Assignments.ListByItems(ctx, userID, kind, ids)
	if err != nil {
		return counts, err
	}
	dismissed, err := t.Assignments.ListDismissed(ctx, userID, kind, ids)
	if err != nil {
		return counts, err
	}
	persons, err := t.persons(ctx, userID, rules, current)
	if err != nil {
		return counts, err
	}
	currentOf, dismissedOf := byItem(current), byItem(dismissed)

	var add []entity.TagAssignment
	var remove []valueobject.ID
	for _, item := range items {
		changes := t.changes(item, rules, persons, currentOf[item.ID], dismissedOf[item.ID])
		for _, w := range changes.Add {
			ruleID := w.RuleID
			a, err := entity.NewTagAssignment(userID, kind, item.ID, w.TagID, valueobject.TagRule, &ruleID, w.Share)
			if err != nil {
				return counts, err
			}
			add = append(add, a)
		}
		for _, a := range changes.Update {
			if err := t.Assignments.Update(ctx, a); err != nil {
				return counts, err
			}
		}
		for _, a := range changes.Remove {
			remove = append(remove, a.ID)
		}
		counts.Added += len(changes.Add)
		counts.Updated += len(changes.Update)
		counts.Removed += len(changes.Remove)
	}
	if err := t.Assignments.Remove(ctx, userID, remove, false); err != nil {
		return counts, err
	}
	return counts, t.Assignments.Create(ctx, add)
}

func (t Tagger) changes(item Item, rules []entity.TagRule, persons map[valueobject.ID]bool, current, dismissed []entity.TagAssignment) service.RuleTagChanges {
	in := service.RuleTagsInput{
		Persons:   persons,
		Current:   current,
		Wanted:    service.EvaluateRules(item.Subject, rules),
		Dismissed: map[valueobject.ID]bool{},
	}
	if item.Kind().IsExpense() {
		amount := item.Amount
		in.Amount = &amount
	}
	for _, d := range dismissed {
		in.Dismissed[d.TagID] = true
	}
	return service.ReconcileRuleTags(in)
}

// persons returns which of the tags the rules give or the items have are person tags.
func (t Tagger) persons(ctx context.Context, userID valueobject.ID, rules []entity.TagRule, current []entity.TagAssignment) (map[valueobject.ID]bool, error) {
	var ids []valueobject.ID
	for _, r := range rules {
		for _, a := range r.Actions {
			ids = append(ids, a.TagID)
		}
	}
	for _, a := range current {
		ids = append(ids, a.TagID)
	}
	tags, err := t.Tags.FindByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := map[valueobject.ID]bool{}
	for _, tag := range tags {
		out[tag.ID] = tag.IsPerson
	}
	return out, nil
}

// Suggest returns, for each item, the tags the enabled rules would give it, without
// saving anything (the invoice import preview).
func (t Tagger) Suggest(ctx context.Context, userID valueobject.ID, items []Item) ([][]dto.ItemTagDTO, error) {
	out := make([][]dto.ItemTagDTO, len(items))
	if len(items) == 0 {
		return out, nil
	}
	rules, err := t.Rules.ListEnabled(ctx, userID)
	if err != nil {
		return nil, err
	}
	persons, err := t.persons(ctx, userID, rules, nil)
	if err != nil {
		return nil, err
	}
	var all []entity.TagAssignment
	perItem := make([][]entity.TagAssignment, len(items))
	for i, item := range items {
		for _, w := range t.changes(item, rules, persons, nil, nil).Add {
			ruleID := w.RuleID
			a := entity.TagAssignment{Kind: item.Kind(), ItemID: item.ID, TagID: w.TagID, Source: valueobject.TagRule, RuleID: &ruleID, Share: w.Share}
			perItem[i] = append(perItem[i], a)
			all = append(all, a)
		}
	}
	tags, err := t.tagsOf(ctx, userID, all)
	if err != nil {
		return nil, err
	}
	for i := range items {
		out[i] = toItemTagDTOs(perItem[i], tags)
	}
	return out, nil
}

// Load returns the tags of each item, by item ID; every item gets a (possibly empty) list.
func (t Tagger) Load(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, ids []valueobject.ID) (map[valueobject.ID][]dto.ItemTagDTO, error) {
	out := make(map[valueobject.ID][]dto.ItemTagDTO, len(ids))
	for _, id := range ids {
		out[id] = []dto.ItemTagDTO{}
	}
	assignments, err := t.Assignments.ListByItems(ctx, userID, kind, ids)
	if err != nil {
		return nil, err
	}
	tags, err := t.tagsOf(ctx, userID, assignments)
	if err != nil {
		return nil, err
	}
	for item, as := range byItem(assignments) {
		out[item] = toItemTagDTOs(as, tags)
	}
	return out, nil
}

// LoadOne returns the tags of one item.
func (t Tagger) LoadOne(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, id valueobject.ID) ([]dto.ItemTagDTO, error) {
	tags, err := t.Load(ctx, userID, kind, []valueobject.ID{id})
	return tags[id], err
}

// Set replaces the item's tags with refs. A listed rule tag stays a rule tag unless its
// share changes (then it becomes manual). Every tag left out, manual or from a rule, is
// dismissed, so applying the rules won't add it back; listing it again clears that.
func (t Tagger) Set(ctx context.Context, userID valueobject.ID, item Item, refs []dto.TagRefDTO) ([]dto.ItemTagDTO, error) {
	kind := item.Kind()
	wanted, err := t.parseRefs(ctx, userID, item, refs)
	if err != nil {
		return nil, err
	}
	current, err := t.Assignments.ListByItems(ctx, userID, kind, []valueobject.ID{item.ID})
	if err != nil {
		return nil, err
	}
	currentOf := map[valueobject.ID]entity.TagAssignment{}
	for _, a := range current {
		currentOf[a.TagID] = a
	}

	var add []entity.TagAssignment
	listed := map[valueobject.ID]bool{}
	for _, w := range wanted {
		listed[w.TagID] = true
		cur, ok := currentOf[w.TagID]
		switch {
		case !ok:
			add = append(add, w)
		case !valueobject.SameShare(cur.Share, w.Share):
			cur.Source, cur.RuleID, cur.Share = valueobject.TagManual, nil, w.Share
			if err := t.Assignments.Update(ctx, cur); err != nil {
				return nil, err
			}
		}
	}
	var dismissed []valueobject.ID
	for _, a := range current {
		if !listed[a.TagID] {
			dismissed = append(dismissed, a.ID)
		}
	}
	if err := t.Assignments.Remove(ctx, userID, dismissed, true); err != nil {
		return nil, err
	}
	if err := t.Assignments.Create(ctx, add); err != nil {
		return nil, err
	}
	return t.LoadOne(ctx, userID, kind, item.ID)
}

// parseRefs turns refs into manual assignments of the item and validates them.
func (t Tagger) parseRefs(ctx context.Context, userID valueobject.ID, item Item, refs []dto.TagRefDTO) ([]entity.TagAssignment, error) {
	out := make([]entity.TagAssignment, 0, len(refs))
	ids := make([]valueobject.ID, 0, len(refs))
	for _, ref := range refs {
		tagID, err := ParseTagID(ref.TagID)
		if err != nil {
			return nil, err
		}
		share, err := ParseShare(ref.Share)
		if err != nil {
			return nil, err
		}
		a, err := entity.NewTagAssignment(userID, item.Kind(), item.ID, tagID, valueobject.TagManual, nil, share)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
		ids = append(ids, tagID)
	}
	tags, err := t.Tags.FindByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[valueobject.ID]entity.Tag, len(tags))
	for _, tag := range tags {
		byID[tag.ID] = tag
	}
	return out, service.ValidateAssignments(item.Kind(), item.Amount, byID, out)
}

// Remove deletes every tag of the items, which are being deleted.
func (t Tagger) Remove(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, ids ...valueobject.ID) error {
	return t.Assignments.DeleteByItems(ctx, userID, kind, ids)
}

// tagsOf loads the tags of the assignments, by ID.
func (t Tagger) tagsOf(ctx context.Context, userID valueobject.ID, assignments []entity.TagAssignment) (map[valueobject.ID]entity.Tag, error) {
	ids := make([]valueobject.ID, len(assignments))
	for i, a := range assignments {
		ids[i] = a.TagID
	}
	tags, err := t.Tags.FindByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[valueobject.ID]entity.Tag, len(tags))
	for _, tag := range tags {
		out[tag.ID] = tag
	}
	return out, nil
}

func byItem(assignments []entity.TagAssignment) map[valueobject.ID][]entity.TagAssignment {
	out := map[valueobject.ID][]entity.TagAssignment{}
	for _, a := range assignments {
		out[a.ItemID] = append(out[a.ItemID], a)
	}
	return out
}

// toItemTagDTOs maps assignments to DTOs, ordered like tags lists (by name); assignments
// of a tag that is gone are left out.
func toItemTagDTOs(assignments []entity.TagAssignment, tags map[valueobject.ID]entity.Tag) []dto.ItemTagDTO {
	out := []dto.ItemTagDTO{}
	for _, a := range assignments {
		tag, ok := tags[a.TagID]
		if !ok {
			continue
		}
		out = append(out, dto.ItemTagDTO{
			TagID:    tag.ID.String(),
			Name:     tag.Name,
			Color:    tag.Color,
			IsPerson: tag.IsPerson,
			Source:   string(a.Source),
			RuleID:   application.FormatOptionalID(a.RuleID),
			Share:    ToShareDTO(a.Share),
		})
	}
	sortByName(out)
	return out
}

// Matching returns the IDs of the items of kind that the selection matches, for filtering
// a listing of series. A nil selection returns nil, meaning "no filter"; a selection that
// matches nothing returns an empty, non-nil set.
func (t Tagger) Matching(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, sel *repository.TagSelection) (map[valueobject.ID]bool, error) {
	if sel == nil {
		return nil, nil
	}
	ids, err := t.Assignments.ItemsWithTags(ctx, userID, kind, *sel)
	if err != nil {
		return nil, err
	}
	out := make(map[valueobject.ID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// Validate checks the item's current tags against its amount, for when the amount of a
// series changes: the person shares must still fit (ADR 0020). It saves nothing.
func (t Tagger) Validate(ctx context.Context, userID valueobject.ID, item Item) error {
	current, err := t.Assignments.ListByItems(ctx, userID, item.Kind(), []valueobject.ID{item.ID})
	if err != nil || len(current) == 0 {
		return err
	}
	tags, err := t.tagsOf(ctx, userID, current)
	if err != nil {
		return err
	}
	return service.ValidateAssignments(item.Kind(), item.Amount, tags, current)
}

// CheckRefs validates refs for the item exactly as Set would, without saving anything. The
// invoice confirmation uses it to refuse bad tags before it writes a single row.
func (t Tagger) CheckRefs(ctx context.Context, userID valueobject.ID, item Item, refs []dto.TagRefDTO) error {
	_, err := t.parseRefs(ctx, userID, item, refs)
	return err
}
