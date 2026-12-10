package tagging_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestTagNew(t *testing.T) {
	f := newFixture(t)
	lu, plain := f.tag("Luiza", true), f.tag("plain", false)
	rule := f.rule("uber", 0, action(lu, pct(t, 5000)), action(plain, nil))
	f.rule("ifood", 0, action(plain, nil))

	item := f.expense("DL *UberRides", 1000)
	if err := f.tagger.TagNew(f.ctx, f.user, item); err != nil {
		t.Fatal(err)
	}
	got := f.tagsOf(item)
	if len(got) != 2 || got[0].Name != "Luiza" || got[0].Source != "RULE" || got[0].RuleID == nil || *got[0].RuleID != rule.ID.String() ||
		got[0].Share == nil || *got[0].Share.Percent != "50.00" || got[1].Name != "plain" || got[1].Share != nil {
		t.Errorf("tags = %+v", got)
	}

	other := f.expense("Market", 1000)
	_ = f.tagger.TagNew(f.ctx, f.user, other)
	if got := f.tagsOf(other); len(got) != 0 {
		t.Errorf("a non-matching item got %+v", got)
	}
}

func TestTagNewIgnoresDisabledRules(t *testing.T) {
	f := newFixture(t)
	tag := f.tag("a", false)
	rule := f.rule("uber", 0, action(tag, nil))
	off := false
	if err := rule.Change(entity.TagRuleDetails{Enabled: &off}); err != nil {
		t.Fatal(err)
	}
	_ = f.repos.TagRules.Update(f.ctx, rule)

	item := f.expense("uber", 1000)
	_ = f.tagger.TagNew(f.ctx, f.user, item)
	if got := f.tagsOf(item); len(got) != 0 {
		t.Errorf("a disabled rule tagged the item: %+v", got)
	}
}

func TestRefreshCounts(t *testing.T) {
	f := newFixture(t)
	a, b, lu := f.tag("a", false), f.tag("b", false), f.tag("Luiza", true)
	rule := f.rule("uber", 0, action(a, nil), action(lu, pct(t, 5000)))

	item := f.expense("uber", 1000)
	counts, err := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item})
	if err != nil || counts != (tagging.RefreshCounts{Added: 2}) {
		t.Fatalf("first refresh = %+v, %v", counts, err)
	}
	if counts, _ := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item}); counts != (tagging.RefreshCounts{}) {
		t.Errorf("nothing changed, got %+v", counts)
	}

	// The rule now gives a different share and another tag, and no longer gives a.
	if err := rule.Change(entity.TagRuleDetails{Actions: &[]entity.RuleAction{action(lu, pct(t, 3000)), action(b, nil)}}); err != nil {
		t.Fatal(err)
	}
	_ = f.repos.TagRules.Update(f.ctx, rule)
	counts, err = f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item})
	if err != nil || counts != (tagging.RefreshCounts{Added: 1, Updated: 1, Removed: 1}) {
		t.Fatalf("second refresh = %+v, %v", counts, err)
	}
	if got := names(f.tagsOf(item)); !slices.Equal(got, []string{"b", "Luiza"}) {
		t.Errorf("tags = %v", got)
	}
}

func TestRefreshLeavesManualAndDismissedAlone(t *testing.T) {
	f := newFixture(t)
	a, b := f.tag("a", false), f.tag("b", false)
	f.rule("uber", 0, action(a, nil), action(b, nil))
	item := f.expense("uber", 1000)

	// a is added by hand; b comes from the rule and is then removed by hand (dismissed).
	_ = f.tagger.TagNew(f.ctx, f.user, item)
	if _, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(a, nil)}); err != nil {
		t.Fatal(err)
	}
	counts, err := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item})
	if err != nil || counts != (tagging.RefreshCounts{}) {
		t.Errorf("refresh = %+v, %v; want no change", counts, err)
	}
	if got := names(f.tagsOf(item)); !slices.Equal(got, []string{"a"}) {
		t.Errorf("tags = %v", got)
	}
}

func TestRefreshSkipsOverflowingShares(t *testing.T) {
	f := newFixture(t)
	lu, ze := f.tag("Luiza", true), f.tag("Ze", true)
	f.rule("uber", 1, action(lu, pct(t, 6000)))
	f.rule("uber", 2, action(ze, pct(t, 5000)))
	item := f.expense("uber", 1000)

	counts, err := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item})
	if err != nil || counts.Added != 1 {
		t.Fatalf("refresh = %+v, %v", counts, err)
	}
	if got := names(f.tagsOf(item)); !slices.Equal(got, []string{"Luiza"}) {
		t.Errorf("the higher priority keeps its share, got %v", got)
	}
}

func TestRefreshMixedKindsIsAnError(t *testing.T) {
	f := newFixture(t)
	tag := f.tag("a", false)
	f.rule("uber", 0, action(tag, nil))
	_, err := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{f.expense("uber", 100), f.income("uber")})
	if err == nil {
		t.Fatal("items of different kinds must be refused")
	}
	if got := f.tagsOf(f.income("uber")); len(got) != 0 {
		t.Errorf("nothing should be written: %+v", got)
	}
}

func TestRefreshWithExplicitRules(t *testing.T) {
	f := newFixture(t)
	tag := f.tag("a", false)
	stored := f.rule("uber", 0, action(tag, nil))
	item := f.expense("uber", 1000)

	// An explicit empty list is not "load the enabled rules".
	counts, err := f.tagger.RefreshWith(f.ctx, f.user, []tagging.Item{item}, []entity.TagRule{})
	if err != nil || counts != (tagging.RefreshCounts{}) {
		t.Errorf("empty rules = %+v, %v", counts, err)
	}
	counts, err = f.tagger.RefreshWith(f.ctx, f.user, []tagging.Item{item}, []entity.TagRule{stored})
	if err != nil || counts.Added != 1 {
		t.Errorf("given rules = %+v, %v", counts, err)
	}
}

func TestRefreshOfManyItems(t *testing.T) {
	f := newFixture(t)
	tag := f.tag("a", false)
	f.rule("uber", 0, action(tag, nil))
	items := []tagging.Item{f.expense("uber 1", 100), f.expense("market", 100), f.expense("uber 2", 100)}
	counts, err := f.tagger.Refresh(f.ctx, f.user, items)
	if err != nil || counts.Added != 2 {
		t.Fatalf("refresh = %+v, %v", counts, err)
	}
	if counts, err := f.tagger.Refresh(f.ctx, f.user, nil); err != nil || counts != (tagging.RefreshCounts{}) {
		t.Errorf("no items = %+v, %v", counts, err)
	}
}

func TestSuggest(t *testing.T) {
	f := newFixture(t)
	lu := f.tag("Luiza", true)
	f.rule("uber", 0, action(lu, pct(t, 2500)))
	items := []tagging.Item{f.expense("uber", 1000), f.expense("market", 1000)}

	got, err := f.tagger.Suggest(f.ctx, f.user, items)
	if err != nil || len(got) != 2 {
		t.Fatalf("Suggest = %+v, %v", got, err)
	}
	if len(got[0]) != 1 || got[0][0].Name != "Luiza" || got[0][0].Source != "RULE" || *got[0][0].Share.Percent != "25.00" || len(got[1]) != 0 {
		t.Errorf("suggestions = %+v", got)
	}
	if n := len(f.repos.TagAssignments.Rows); n != 0 {
		t.Errorf("Suggest saved %d assignments", n)
	}
	if got, err := f.tagger.Suggest(f.ctx, f.user, nil); err != nil || len(got) != 0 {
		t.Errorf("no items = %+v, %v", got, err)
	}
}

func TestLoad(t *testing.T) {
	f := newFixture(t)
	b, a, gone := f.tag("b", false), f.tag("A", false), f.tag("gone", false)
	item, bare := f.expense("x", 100), f.expense("y", 100)
	if _, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(b, nil), ref(a, nil), ref(gone, nil)}); err != nil {
		t.Fatal(err)
	}
	_ = f.repos.Tags.SoftDelete(f.ctx, f.user, gone.ID)

	got, err := f.tagger.Load(f.ctx, f.user, valueobject.TaggedExpense, []valueobject.ID{item.ID, bare.ID})
	if err != nil {
		t.Fatal(err)
	}
	if n := names(got[item.ID]); !slices.Equal(n, []string{"A", "b"}) {
		t.Errorf("tags sorted by name without the deleted one, got %v", n)
	}
	if list, ok := got[bare.ID]; !ok || list == nil || len(list) != 0 {
		t.Errorf("an untagged item needs an empty, non-nil list, got %#v", list)
	}

	// Another user sees nothing.
	otherCtx, other := ts.UserContext(t)
	got, _ = f.tagger.Load(otherCtx, other, valueobject.TaggedExpense, []valueobject.ID{item.ID})
	if len(got[item.ID]) != 0 {
		t.Errorf("another user sees %+v", got[item.ID])
	}
}

func TestSet(t *testing.T) {
	f := newFixture(t)
	lu, ze, plain := f.tag("Luiza", true), f.tag("Ze", true), f.tag("plain", false)
	item := f.expense("x", 1000)

	got, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, percent("40")), ref(plain, nil)})
	if err != nil || len(got) != 2 || got[0].Source != "MANUAL" || *got[0].Share.Percent != "40.00" {
		t.Fatalf("Set = %+v, %v", got, err)
	}
	// Changing a share, adding and dropping tags in one go.
	got, err = f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, amount("100.00")), ref(ze, nil)})
	if err == nil {
		t.Fatalf("100.00 + a shareless person on 10.00 must overflow, got %+v", got)
	}
	got, err = f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, amount("3.00")), ref(ze, percent("50"))})
	if err != nil || !slices.Equal(names(got), []string{"Luiza", "Ze"}) || *got[0].Share.Amount != "3.00" {
		t.Fatalf("Set = %+v, %v", got, err)
	}
	if got, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{}); err != nil || len(got) != 0 {
		t.Errorf("an empty list clears the tags: %+v, %v", got, err)
	}
}

func TestSetKeepsAListedRuleTag(t *testing.T) {
	f := newFixture(t)
	lu := f.tag("Luiza", true)
	f.rule("uber", 0, action(lu, pct(t, 5000)))
	item := f.expense("uber", 1000)
	_ = f.tagger.TagNew(f.ctx, f.user, item)

	got, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, percent("50"))})
	if err != nil || len(got) != 1 || got[0].Source != "RULE" || got[0].RuleID == nil {
		t.Errorf("a listed rule tag with the same share stays RULE: %+v, %v", got, err)
	}
	got, _ = f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, percent("20"))})
	if len(got) != 1 || got[0].Source != "MANUAL" || got[0].RuleID != nil || *got[0].Share.Percent != "20.00" {
		t.Errorf("a changed share makes it MANUAL: %+v", got)
	}
}

func TestSetDismissesARemovedRuleTag(t *testing.T) {
	f := newFixture(t)
	tag := f.tag("fromRule", false)
	f.rule("uber", 0, action(tag, nil))
	item := f.expense("uber", 1000)
	_ = f.tagger.TagNew(f.ctx, f.user, item)

	if _, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{}); err != nil {
		t.Fatal(err)
	}
	counts, err := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item})
	if err != nil || counts != (tagging.RefreshCounts{}) {
		t.Errorf("rules must not bring back a removed tag: %+v, %v", counts, err)
	}
	if got := f.tagsOf(item); len(got) != 0 {
		t.Errorf("tags = %+v", got)
	}

	// Adding it by hand again works and clears the dismissal: removing it and
	// refreshing now leaves it dismissed again, not re-added.
	if got, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(tag, nil)}); err != nil || len(got) != 1 || got[0].Source != "MANUAL" {
		t.Errorf("re-adding by hand = %+v, %v", got, err)
	}
}

func TestSetDismissesAManualTagALaterRuleGives(t *testing.T) {
	f := newFixture(t)
	tag := f.tag("a", false)
	item := f.expense("uber", 1000)
	if _, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(tag, nil)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{}); err != nil {
		t.Fatal(err)
	}
	f.rule("uber", 0, action(tag, nil))
	if counts, err := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item}); err != nil || counts.Added != 0 {
		t.Errorf("a manual tag removed by hand came back: %+v, %v", counts, err)
	}
}

func TestSetValidationSavesNothing(t *testing.T) {
	f := newFixture(t)
	a, lu := f.tag("a", false), f.tag("Luiza", true)
	item := f.expense("x", 1000)
	_, _ = f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(a, nil)})

	for name, refs := range map[string][]dto.TagRefDTO{
		"share on a normal tag": {ref(a, percent("10"))},
		"overflow":              {ref(lu, percent("60")), {TagID: lu.ID.String()}},
		"unknown tag":           {{TagID: item.ID.String()}},
		"malformed tag":         {{TagID: "x"}},
		"bad share":             {ref(lu, percent("0"))},
	} {
		if _, err := f.tagger.Set(f.ctx, f.user, item, refs); !isValidation(err) {
			t.Errorf("%s: expected a validation error, got %v", name, err)
		}
	}
	if got := names(f.tagsOf(item)); !slices.Equal(got, []string{"a"}) {
		t.Errorf("a failed Set changed the tags: %v", got)
	}

	// Another user's tag doesn't exist for this user.
	otherCtx, other := ts.UserContext(t)
	theirs, _ := entity.NewTag(other, "theirs", "", false)
	_ = f.repos.Tags.Create(otherCtx, theirs)
	if _, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(theirs, nil)}); !isValidation(err) {
		t.Errorf("another user's tag should be a 422, got %v", err)
	}
}

func TestRemoveDeletesOnlyTheItemsAssignments(t *testing.T) {
	f := newFixture(t)
	a := f.tag("a", false)
	item, other := f.expense("x", 100), f.expense("y", 100)
	for _, it := range []tagging.Item{item, other} {
		_, _ = f.tagger.Set(f.ctx, f.user, it, []dto.TagRefDTO{ref(a, nil)})
	}
	if err := f.tagger.Remove(f.ctx, f.user, valueobject.TaggedExpense, item.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.tagsOf(item); len(got) != 0 {
		t.Errorf("tags left: %+v", got)
	}
	if got := f.tagsOf(other); len(got) != 1 {
		t.Errorf("another item lost its tags: %+v", got)
	}
}

func TestMatching(t *testing.T) {
	f := newFixture(t)
	a, b := f.tag("a", false), f.tag("b", false)
	onlyA, both, none := f.income("x"), f.income("y"), f.income("z")
	set := func(it tagging.Item, tags ...entity.Tag) {
		var refs []dto.TagRefDTO
		for _, tg := range tags {
			refs = append(refs, ref(tg, nil))
		}
		if _, err := f.tagger.Set(f.ctx, f.user, it, refs); err != nil {
			t.Fatal(err)
		}
	}
	set(onlyA, a)
	set(both, a, b)
	set(none)

	if got, err := f.tagger.Matching(f.ctx, f.user, valueobject.TaggedIncome, nil); err != nil || got != nil {
		t.Errorf("no selection = %v, %v; want nil (no filter)", got, err)
	}
	any, err := f.tagger.Matching(f.ctx, f.user, valueobject.TaggedIncome, &repository.TagSelection{TagIDs: []valueobject.ID{a.ID, b.ID}, Match: valueobject.MatchAnyTag})
	if err != nil || len(any) != 2 || !any[onlyA.ID] || !any[both.ID] {
		t.Errorf("any = %v, %v", any, err)
	}
	all, _ := f.tagger.Matching(f.ctx, f.user, valueobject.TaggedIncome, &repository.TagSelection{TagIDs: []valueobject.ID{a.ID, b.ID}, Match: valueobject.MatchAllTags})
	if len(all) != 1 || !all[both.ID] {
		t.Errorf("all = %v", all)
	}
	// A selection that matches nothing is an empty, non-nil set: the caller keeps nothing.
	empty, _ := f.tagger.Matching(f.ctx, f.user, valueobject.TaggedIncome, &repository.TagSelection{TagIDs: []valueobject.ID{none.ID}})
	if empty == nil || len(empty) != 0 {
		t.Errorf("no match = %#v, want an empty non-nil set", empty)
	}
}

func TestValidateChecksTheCurrentTagsAgainstTheAmount(t *testing.T) {
	f := newFixture(t)
	lu := f.tag("Luiza", true)
	item := f.expense("rent", 10000)
	item.Subject.Kind = valueobject.TaggedRecurringExpense
	if _, err := f.tagger.Set(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, amount("40.00"))}); err != nil {
		t.Fatal(err)
	}

	item.Amount = valueobject.NewMoney(4000)
	if err := f.tagger.Validate(f.ctx, f.user, item); err != nil {
		t.Errorf("a share equal to the amount fits: %v", err)
	}
	item.Amount = valueobject.NewMoney(3000)
	if err := f.tagger.Validate(f.ctx, f.user, item); !isValidation(err) {
		t.Errorf("a share above the new amount = %v, want validation error", err)
	}
	if err := f.tagger.Validate(f.ctx, f.user, f.expense("other", 1)); err != nil {
		t.Errorf("an untagged item is always valid: %v", err)
	}
}

func TestCheckRefsValidatesWithoutSaving(t *testing.T) {
	f := newFixture(t)
	lu := f.tag("Luiza", true)
	item := f.expense("x", 1000)
	if err := f.tagger.CheckRefs(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, percent("60"))}); err != nil {
		t.Errorf("valid refs: %v", err)
	}
	if err := f.tagger.CheckRefs(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, percent("60")), ref(lu, nil)}); !isValidation(err) {
		t.Errorf("duplicate tag = %v, want validation error", err)
	}
	if err := f.tagger.CheckRefs(f.ctx, f.user, item, []dto.TagRefDTO{ref(lu, amount("11.00"))}); !isValidation(err) {
		t.Errorf("a share above the amount = %v, want validation error", err)
	}
	if got := f.tagsOf(item); len(got) != 0 {
		t.Errorf("CheckRefs saved %+v", got)
	}
}

func TestRefreshStopsAtTheTagLimit(t *testing.T) {
	f := newFixture(t)
	item := f.expense("uber", 1000)
	var refs []dto.TagRefDTO
	for i := 0; i < 19; i++ {
		refs = append(refs, ref(f.tag(fmt.Sprintf("m%d", i), false), nil))
	}
	if _, err := f.tagger.Set(f.ctx, f.user, item, refs); err != nil {
		t.Fatal(err)
	}
	e1, e2 := f.tag("e1", false), f.tag("e2", false)
	f.rule("uber", 0, action(e1, nil), action(e2, nil))

	counts, err := f.tagger.Refresh(f.ctx, f.user, []tagging.Item{item})
	if err != nil || counts != (tagging.RefreshCounts{Added: 1}) {
		t.Fatalf("refresh = %+v, %v; want one tag added", counts, err)
	}
	if got := f.tagsOf(item); len(got) != 20 {
		t.Errorf("%d tags, want 20", len(got))
	}
	// The item can be saved again with the tags it has.
	var current []dto.TagRefDTO
	for _, tg := range f.tagsOf(item) {
		current = append(current, dto.TagRefDTO{TagID: tg.TagID})
	}
	if _, err := f.tagger.Set(f.ctx, f.user, item, current); err != nil {
		t.Errorf("setting the current tags back: %v", err)
	}
}
