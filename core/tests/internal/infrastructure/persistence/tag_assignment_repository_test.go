package persistence_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

func assignment(t *testing.T, u entity.User, kind valueobject.TaggedKind, item, tag valueobject.ID, source valueobject.TagSource, rule *valueobject.ID, share *valueobject.Share) entity.TagAssignment {
	t.Helper()
	a, err := entity.NewTagAssignment(u.ID, kind, item, tag, source, rule, share)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func newItemID(t *testing.T) valueobject.ID {
	t.Helper()
	id, err := valueobject.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func create(t *testing.T, ctx context.Context, repo persistence.TagAssignmentRepository, as ...entity.TagAssignment) {
	t.Helper()
	if err := repo.Create(ctx, as); err != nil {
		t.Fatalf("Create: %v", err)
	}
}

func TestTagAssignmentRepositoryRoundTripEveryKind(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	lu := storedTag(t, db, ctx, me, "Luiza", true)
	rule := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: lu.ID})
	expense := storedExpense(t, db, ctx, me, "x", day(2026, 1, 1))

	items := map[valueobject.TaggedKind]valueobject.ID{
		valueobject.TaggedExpense:          expense.ID,
		valueobject.TaggedIncome:           newItemID(t),
		valueobject.TaggedRecurringExpense: newItemID(t),
	}
	shares := []*valueobject.Share{percentShare(t, 2500), amountShare(t, 1234), nil}
	i := 0
	for kind, item := range items {
		share := shares[i]
		i++
		var a entity.TagAssignment
		if share == nil {
			a = assignment(t, me, kind, item, lu.ID, valueobject.TagRule, &rule.ID, nil)
		} else {
			a = assignment(t, me, kind, item, lu.ID, valueobject.TagManual, nil, share)
		}
		create(t, ctx, repo, a)
		got, err := repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{item})
		if err != nil || len(got) != 1 {
			t.Fatalf("%s: ListByItems = %+v, %v", kind, got, err)
		}
		g := got[0]
		if g.ID != a.ID || g.Kind != kind || g.ItemID != item || g.TagID != lu.ID || g.Source != a.Source ||
			!valueobject.SameShare(g.Share, a.Share) || (g.RuleID == nil) != (a.RuleID == nil) {
			t.Errorf("%s: round trip changed the assignment:\n got %+v\nwant %+v", kind, g, a)
		}
		if share != nil && g.Share == nil {
			t.Errorf("%s: the share was lost", kind)
		}
	}
}

func TestTagAssignmentRepositoryListByItemsScope(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	_, you := ownerContext(t, db, "you@example.com")
	tag := storedTag(t, db, ctx, me, "t", false)
	item := newItemID(t)
	create(t, ctx, repo, assignment(t, me, valueobject.TaggedIncome, item, tag.ID, valueobject.TagManual, nil, nil))

	if got, _ := repo.ListByItems(ctx, you.ID, valueobject.TaggedIncome, []valueobject.ID{item}); len(got) != 0 {
		t.Errorf("another user sees %d assignments", len(got))
	}
	if got, _ := repo.ListByItems(ctx, me.ID, valueobject.TaggedRecurringExpense, []valueobject.ID{item}); len(got) != 0 {
		t.Errorf("another kind sees %d assignments", len(got))
	}
	if got, err := repo.ListByItems(ctx, me.ID, valueobject.TaggedIncome, nil); err != nil || len(got) != 0 {
		t.Errorf("no items = %+v, %v", got, err)
	}
}

func TestTagAssignmentRepositoryDuplicate(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	tag := storedTag(t, db, ctx, me, "t", false)
	item := newItemID(t)
	create(t, ctx, repo, assignment(t, me, valueobject.TaggedIncome, item, tag.ID, valueobject.TagManual, nil, nil))
	err := repo.Create(ctx, []entity.TagAssignment{assignment(t, me, valueobject.TaggedIncome, item, tag.ID, valueobject.TagManual, nil, nil)})
	if !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("duplicate (item, tag) should conflict, got %v", err)
	}
	// The same tag on another item is fine.
	create(t, ctx, repo, assignment(t, me, valueobject.TaggedIncome, newItemID(t), tag.ID, valueobject.TagManual, nil, nil))
}

func TestTagAssignmentRepositoryRemoveAndDismiss(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a, b := storedTag(t, db, ctx, me, "a", false), storedTag(t, db, ctx, me, "b", false)
	item := newItemID(t)
	kind := valueobject.TaggedRecurringExpense
	ra := assignment(t, me, kind, item, a.ID, valueobject.TagManual, nil, nil)
	rb := assignment(t, me, kind, item, b.ID, valueobject.TagManual, nil, nil)
	create(t, ctx, repo, ra, rb)
	ids := []valueobject.ID{item}

	if err := repo.Remove(ctx, me.ID, []valueobject.ID{ra.ID}, false); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remove(ctx, me.ID, []valueobject.ID{rb.ID}, true); err != nil {
		t.Fatal(err)
	}
	if live, _ := repo.ListByItems(ctx, me.ID, kind, ids); len(live) != 0 {
		t.Errorf("%d live assignments after removing both", len(live))
	}
	dismissed, err := repo.ListDismissed(ctx, me.ID, kind, ids)
	if err != nil || len(dismissed) != 1 || dismissed[0].TagID != b.ID {
		t.Fatalf("ListDismissed = %+v, %v; want only b", dismissed, err)
	}
	if by := deletedBy(t, db, "tag_assignments", rb.ID.Value); by == nil || *by != me.ID.Value {
		t.Errorf("deleted_by of a dismissed assignment = %v", by)
	}
	if err := repo.Remove(ctx, me.ID, nil, true); err != nil {
		t.Errorf("Remove(nothing): %v", err)
	}

	// Adding the dismissed tag again clears the dismissal.
	create(t, ctx, repo, assignment(t, me, kind, item, b.ID, valueobject.TagManual, nil, nil))
	if dismissed, _ := repo.ListDismissed(ctx, me.ID, kind, ids); len(dismissed) != 0 {
		t.Errorf("dismissal not cleared: %+v", dismissed)
	}
}

func TestTagAssignmentRepositoryCreateClearsOnlyItsPair(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a, b := storedTag(t, db, ctx, me, "a", false), storedTag(t, db, ctx, me, "b", false)
	kind := valueobject.TaggedIncome
	item1, item2 := newItemID(t), newItemID(t)
	// Dismissed: (item1, a), (item2, b). Re-adding (item1, b) must clear neither.
	var all []entity.TagAssignment
	for _, p := range [][2]valueobject.ID{{item1, a.ID}, {item2, b.ID}} {
		x := assignment(t, me, kind, p[0], p[1], valueobject.TagManual, nil, nil)
		create(t, ctx, repo, x)
		all = append(all, x)
	}
	if err := repo.Remove(ctx, me.ID, []valueobject.ID{all[0].ID, all[1].ID}, true); err != nil {
		t.Fatal(err)
	}
	create(t, ctx, repo, assignment(t, me, kind, item1, b.ID, valueobject.TagManual, nil, nil))
	if d, _ := repo.ListDismissed(ctx, me.ID, kind, []valueobject.ID{item1, item2}); len(d) != 2 {
		t.Errorf("%d dismissals left, want 2", len(d))
	}
}

func TestTagAssignmentRepositoryUpdate(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	lu := storedTag(t, db, ctx, me, "Luiza", true)
	rule := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: lu.ID})
	item := newItemID(t)
	kind := valueobject.TaggedRecurringExpense
	a := assignment(t, me, kind, item, lu.ID, valueobject.TagRule, &rule.ID, percentShare(t, 5000))
	create(t, ctx, repo, a)

	a.Source, a.RuleID, a.Share = valueobject.TagManual, nil, amountShare(t, 700)
	if err := repo.Update(ctx, a); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{item})
	if len(got) != 1 || got[0].Source != valueobject.TagManual || got[0].RuleID != nil || !valueobject.SameShare(got[0].Share, a.Share) {
		t.Errorf("after update = %+v", got)
	}
	a.Share = nil
	_ = repo.Update(ctx, a)
	got, _ = repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{item})
	if got[0].Share != nil {
		t.Errorf("the share should be cleared: %+v", got[0].Share)
	}
	missing := assignment(t, me, kind, item, lu.ID, valueobject.TagManual, nil, nil)
	if err := repo.Update(ctx, missing); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("Update of an unknown assignment: %v", err)
	}
}

func TestTagAssignmentRepositoryDeleteBy(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a, b := storedTag(t, db, ctx, me, "a", false), storedTag(t, db, ctx, me, "b", false)
	kind := valueobject.TaggedIncome
	item1, item2 := newItemID(t), newItemID(t)
	create(t, ctx, repo,
		assignment(t, me, kind, item1, a.ID, valueobject.TagManual, nil, nil),
		assignment(t, me, kind, item1, b.ID, valueobject.TagManual, nil, nil),
		assignment(t, me, kind, item2, a.ID, valueobject.TagManual, nil, nil),
	)
	if err := repo.DeleteByItems(ctx, me.ID, kind, []valueobject.ID{item1}); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{item1, item2}); len(got) != 1 || got[0].ItemID != item2 {
		t.Errorf("after DeleteByItems = %+v", got)
	}
	if d, _ := repo.ListDismissed(ctx, me.ID, kind, []valueobject.ID{item1}); len(d) != 0 {
		t.Errorf("deleting an item must not dismiss its tags: %+v", d)
	}
	if err := repo.DeleteByTag(ctx, me.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{item1, item2}); len(got) != 0 {
		t.Errorf("after DeleteByTag = %+v", got)
	}
	if err := repo.DeleteByItems(ctx, me.ID, kind, nil); err != nil {
		t.Errorf("DeleteByItems(nothing): %v", err)
	}
}

func TestTagAssignmentRepositoryItemsWithTags(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	ctx2, you := ownerContext(t, db, "you@example.com")
	a, b, c := storedTag(t, db, ctx, me, "a", false), storedTag(t, db, ctx, me, "b", false), storedTag(t, db, ctx, me, "c", false)
	theirs := storedTag(t, db, ctx2, you, "a", false)
	kind := valueobject.TaggedIncome
	onlyA, both, onlyC, removed := newItemID(t), newItemID(t), newItemID(t), newItemID(t)
	var removedA entity.TagAssignment
	for _, p := range []struct {
		item valueobject.ID
		tag  entity.Tag
	}{{onlyA, a}, {both, a}, {both, b}, {onlyC, c}, {removed, a}} {
		x := assignment(t, me, kind, p.item, p.tag.ID, valueobject.TagManual, nil, nil)
		if p.item == removed {
			removedA = x
		}
		create(t, ctx, repo, x)
	}
	if err := repo.Remove(ctx, me.ID, []valueobject.ID{removedA.ID}, false); err != nil {
		t.Fatal(err)
	}
	ids := func(sel repository.TagSelection) []valueobject.ID {
		got, err := repo.ItemsWithTags(ctx, me.ID, kind, sel)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	same := func(got []valueobject.ID, want ...valueobject.ID) bool {
		if len(got) != len(want) {
			return false
		}
		for _, w := range want {
			if !slices.Contains(got, w) {
				return false
			}
		}
		return true
	}
	if got := ids(repository.TagSelection{TagIDs: []valueobject.ID{a.ID}, Match: valueobject.MatchAnyTag}); !same(got, onlyA, both) {
		t.Errorf("any(a) = %v (a removed item must not match)", got)
	}
	if got := ids(repository.TagSelection{TagIDs: []valueobject.ID{a.ID, c.ID}, Match: valueobject.MatchAnyTag}); !same(got, onlyA, both, onlyC) {
		t.Errorf("any(a, c) = %v", got)
	}
	if got := ids(repository.TagSelection{TagIDs: []valueobject.ID{a.ID, b.ID}, Match: valueobject.MatchAllTags}); !same(got, both) {
		t.Errorf("all(a, b) = %v", got)
	}
	if got := ids(repository.TagSelection{TagIDs: []valueobject.ID{a.ID, a.ID}, Match: valueobject.MatchAllTags}); !same(got, onlyA, both) {
		t.Errorf("all(a, a) = %v, duplicates must count once", got)
	}
	if got := ids(repository.TagSelection{TagIDs: []valueobject.ID{theirs.ID}, Match: valueobject.MatchAnyTag}); len(got) != 0 {
		t.Errorf("another user's tag matched %v", got)
	}
	if got, _ := repo.ItemsWithTags(ctx, me.ID, valueobject.TaggedRecurringExpense, repository.TagSelection{TagIDs: []valueobject.ID{a.ID}}); len(got) != 0 {
		t.Errorf("another kind matched %v", got)
	}
}

func TestTagAssignmentRepositoryCountShares(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	lu := storedTag(t, db, ctx, me, "Luiza", true)
	kind := valueobject.TaggedRecurringExpense
	withShare := assignment(t, me, kind, newItemID(t), lu.ID, valueobject.TagManual, nil, percentShare(t, 100))
	create(t, ctx, repo,
		withShare,
		assignment(t, me, kind, newItemID(t), lu.ID, valueobject.TagManual, nil, amountShare(t, 100)),
		assignment(t, me, kind, newItemID(t), lu.ID, valueobject.TagManual, nil, nil),
	)
	if n, err := repo.CountShares(ctx, me.ID, lu.ID); err != nil || n != 2 {
		t.Errorf("CountShares = %d, %v; want 2", n, err)
	}
	_ = repo.Remove(ctx, me.ID, []valueobject.ID{withShare.ID}, false)
	if n, _ := repo.CountShares(ctx, me.ID, lu.ID); n != 1 {
		t.Errorf("CountShares after a removal = %d, want 1", n)
	}
}

func TestTagAssignmentRepositoryDetachRules(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	ctx2, you := ownerContext(t, db, "you@example.com")
	lu, plain := storedTag(t, db, ctx, me, "Luiza", true), storedTag(t, db, ctx, me, "plain", false)
	r1 := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: lu.ID})
	r2 := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: plain.ID})
	kind := valueobject.TaggedExpense
	e1, e2 := storedExpense(t, db, ctx, me, "a", day(2026, 1, 1)), storedExpense(t, db, ctx, me, "b", day(2026, 1, 2))
	fromR1 := assignment(t, me, kind, e1.ID, lu.ID, valueobject.TagRule, &r1.ID, percentShare(t, 5000))
	fromR2 := assignment(t, me, kind, e2.ID, plain.ID, valueobject.TagRule, &r2.ID, nil)
	manual := assignment(t, me, kind, e2.ID, lu.ID, valueobject.TagManual, nil, nil)
	create(t, ctx, repo, fromR1, fromR2, manual)

	n, err := repo.DetachRules(ctx, me.ID, []valueobject.ID{r1.ID})
	if err != nil || n != 1 {
		t.Fatalf("DetachRules = %d, %v; want 1", n, err)
	}
	got, _ := repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{e1.ID, e2.ID})
	for _, g := range got {
		switch g.ID {
		case fromR1.ID:
			if g.Source != valueobject.TagManual || g.RuleID != nil || g.Share == nil || g.Share.Bps != 5000 {
				t.Errorf("detached assignment = %+v, want MANUAL with its share", g)
			}
		case fromR2.ID:
			if g.Source != valueobject.TagRule || g.RuleID == nil {
				t.Errorf("another rule's assignment changed: %+v", g)
			}
		}
	}
	if n, err := repo.DetachRules(ctx2, you.ID, []valueobject.ID{r2.ID}); err != nil || n != 0 {
		t.Errorf("another user detached %d, %v", n, err)
	}
	if n, err := repo.DetachRules(ctx, me.ID, nil); err != nil || n != 0 {
		t.Errorf("no rules = %d, %v", n, err)
	}
}

func TestTagAssignmentRepositoryInsideTransaction(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	tag := storedTag(t, db, ctx, me, "t", false)
	item := newItemID(t)
	kind := valueobject.TaggedIncome

	rollback := errors.New("rollback")
	err := persistence.TxManager{DB: db}.WithinTx(ctx, func(ctx context.Context) error {
		create(t, ctx, repo, assignment(t, me, kind, item, tag.ID, valueobject.TagManual, nil, nil))
		if got, _ := repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{item}); len(got) != 1 {
			t.Errorf("the transaction doesn't see its own row: %d", len(got))
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("WithinTx = %v", err)
	}
	if got, _ := repo.ListByItems(ctx, me.ID, kind, []valueobject.ID{item}); len(got) != 0 {
		t.Errorf("a rolled back row is visible: %d", len(got))
	}
}

func TestTagAssignmentTableRejectsInvalidShapes(t *testing.T) {
	db := openTestDB(t)
	ctx, me := ownerContext(t, db, "me@example.com")
	tag := storedTag(t, db, ctx, me, "t", false)
	rule := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: tag.ID})
	e := storedExpense(t, db, ctx, me, "x", day(2026, 1, 1))
	u, tg, rl, ex := me.ID.Value, tag.ID.Value, rule.ID.Value, e.ID.Value
	series := newItemID(t).Value

	insert := func(cols, vals string, args ...any) *gorm.DB {
		return db.Exec("INSERT INTO tag_assignments (id, user_id, tag_id, "+cols+") VALUES (gen_random_uuid(), ?, ?, "+vals+")",
			append([]any{u, tg}, args...)...)
	}
	cases := []struct {
		name string
		err  error
	}{
		{"no item column", insert("source", "'MANUAL'").Error},
		{"two item columns", insert("source, expense_id, income_series_id", "'MANUAL', ?, ?", ex, series).Error},
		{"two shares", insert("source, expense_id, share_bps, share_amount_cents", "'MANUAL', ?, 5000, 100", ex).Error},
		{"RULE without rule_id", insert("source, expense_id", "'RULE', ?", ex).Error},
		{"MANUAL with rule_id", insert("source, expense_id, rule_id", "'MANUAL', ?, ?", ex, rl).Error},
		{"dismissed while live", insert("source, expense_id, dismissed", "'MANUAL', ?, true", ex).Error},
	}
	for _, c := range cases {
		if c.err == nil {
			t.Errorf("%s should be refused by a CHECK", c.name)
		}
	}
}

func TestTagAssignmentRepositoryListByTags(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagAssignmentRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	ctx2, you := ownerContext(t, db, "you@example.com")
	a, b := storedTag(t, db, ctx, me, "a", true), storedTag(t, db, ctx, me, "b", false)
	other := storedTag(t, db, ctx, me, "other", false)
	theirs := storedTag(t, db, ctx2, you, "a", true)
	expense := storedExpense(t, db, ctx, me, "x", day(2026, 1, 1))
	share := percentShare(t, 2500)

	onExpense := assignment(t, me, valueobject.TaggedExpense, expense.ID, a.ID, valueobject.TagManual, nil, share)
	onIncome := assignment(t, me, valueobject.TaggedIncome, newItemID(t), a.ID, valueobject.TagManual, nil, nil)
	onRecurring := assignment(t, me, valueobject.TaggedRecurringExpense, newItemID(t), b.ID, valueobject.TagManual, nil, amountShare(t, 1234))
	removed := assignment(t, me, valueobject.TaggedIncome, newItemID(t), a.ID, valueobject.TagManual, nil, nil)
	dismissed := assignment(t, me, valueobject.TaggedIncome, newItemID(t), b.ID, valueobject.TagManual, nil, nil)
	unrelated := assignment(t, me, valueobject.TaggedIncome, newItemID(t), other.ID, valueobject.TagManual, nil, nil)
	create(t, ctx, repo, onExpense, onIncome, onRecurring, removed, dismissed, unrelated)
	create(t, ctx2, repo, assignment(t, you, valueobject.TaggedIncome, newItemID(t), theirs.ID, valueobject.TagManual, nil, nil))
	if err := repo.Remove(ctx, me.ID, []valueobject.ID{removed.ID}, false); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remove(ctx, me.ID, []valueobject.ID{dismissed.ID}, true); err != nil {
		t.Fatal(err)
	}

	got, err := repo.ListByTags(ctx, me.ID, []valueobject.ID{a.ID, b.ID})
	if err != nil {
		t.Fatal(err)
	}
	ids := map[valueobject.ID]entity.TagAssignment{}
	for _, g := range got {
		ids[g.ID] = g
	}
	if len(got) != 3 || ids[onExpense.ID].Kind != valueobject.TaggedExpense || ids[onIncome.ID].Kind != valueobject.TaggedIncome ||
		ids[onRecurring.ID].Kind != valueobject.TaggedRecurringExpense {
		t.Fatalf("live assignments of the tags, every kind: %+v", got)
	}
	if !valueobject.SameShare(ids[onExpense.ID].Share, share) || ids[onRecurring.ID].Share == nil || ids[onRecurring.ID].Share.Amount.Cents != 1234 {
		t.Errorf("shares lost: %+v", got)
	}

	if got, _ := repo.ListByTags(ctx2, you.ID, []valueobject.ID{a.ID}); len(got) != 0 {
		t.Errorf("another user asking for my tag sees %d assignments", len(got))
	}
	if got, err := repo.ListByTags(ctx, me.ID, nil); err != nil || len(got) != 0 {
		t.Errorf("no tags = %+v, %v", got, err)
	}
}
