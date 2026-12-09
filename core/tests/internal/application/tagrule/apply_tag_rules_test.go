package tagrule_test

import (
	"context"
	"slices"
	"testing"
	"time"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func (f fixture) recurringExpense(t *testing.T, ctx context.Context, user valueobject.ID, description, start string, end *string) entity.RecurringExpense {
	t.Helper()
	var endDate *time.Time
	if end != nil {
		d := ts.MustDate(t, *end)
		endDate = &d
	}
	rule, err := valueobject.NewRecurrence(valueobject.Monthly, 1, ts.MustDate(t, start), endDate)
	if err != nil {
		t.Fatal(err)
	}
	r, err := entity.NewRecurringExpense(user, description, valueobject.NewMoney(1000), rule, entity.RecurringExpenseCharge{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.RecurringExpenses.Create(ctx, r); err != nil {
		t.Fatal(err)
	}
	return r
}

func (f fixture) income(t *testing.T, ctx context.Context, user valueobject.ID, description, date string) entity.Income {
	t.Helper()
	i, err := entity.NewStandaloneIncome(user, description, valueobject.NewMoney(1000), ts.MustDate(t, date))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.Incomes.Create(ctx, i); err != nil {
		t.Fatal(err)
	}
	return i
}

func TestApplyTagRulesTagsExistingItems(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.tag(t, ctx, "a", false)
	hit := f.expense(t, ctx, "Uber trip", "2026-01-10")
	miss := f.expense(t, ctx, "Market", "2026-01-11")
	income := f.income(t, ctx, user, "uber refund", "2026-01-12")
	sub := f.recurringExpense(t, ctx, user, "Uber One", "2026-01-01", nil)

	// The rule is created after the items, so only apply tags them.
	f.mustCreate(t, ctx, "r", "uber", a)
	got, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if err != nil || got != (dto.ApplyTagRulesResponseDTO{Added: 3}) {
		t.Fatalf("apply = %+v, %v; want 3 added (expense, income, recurring expense)", got, err)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedExpense, hit); !slices.Equal(tags, []string{"a:RULE"}) {
		t.Errorf("expense tags = %v", tags)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedExpense, miss); len(tags) != 0 {
		t.Errorf("a non-matching expense got %v", tags)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedIncome, income.SeriesID); len(tags) != 1 {
		t.Errorf("income tags = %v", tags)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedRecurringExpense, sub.SeriesID); len(tags) != 1 {
		t.Errorf("recurring expense tags = %v", tags)
	}

	// Applying again changes nothing.
	got, _ = f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if got != (dto.ApplyTagRulesResponseDTO{}) {
		t.Errorf("second apply = %+v", got)
	}
}

func TestApplyTagRulesRange(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.tag(t, ctx, "a", false)
	early := f.expense(t, ctx, "uber early", "2026-01-05")
	inside := f.expense(t, ctx, "uber inside", "2026-02-10")
	late := f.expense(t, ctx, "uber late", "2026-04-01")
	end := "2026-01-31"
	endedBefore := f.recurringExpense(t, ctx, user, "uber old", "2025-01-01", &end)
	activeInside := f.recurringExpense(t, ctx, user, "uber live", "2025-01-01", nil)
	f.mustCreate(t, ctx, "r", "uber", a)

	got, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{From: ts.Ptr("2026-02-01"), To: ts.Ptr("2026-03-31")})
	if err != nil || got.Added != 2 {
		t.Fatalf("apply = %+v, %v; want the inside expense and the live series", got, err)
	}
	for name, id := range map[string]valueobject.ID{"early": early, "late": late} {
		if tags := f.tagsOf(t, ctx, valueobject.TaggedExpense, id); len(tags) != 0 {
			t.Errorf("%s expense is out of range but got %v", name, tags)
		}
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedExpense, inside); len(tags) != 1 {
		t.Errorf("inside = %v", tags)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedRecurringExpense, endedBefore.SeriesID); len(tags) != 0 {
		t.Errorf("a series ended before the range got %v", tags)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedRecurringExpense, activeInside.SeriesID); len(tags) != 1 {
		t.Errorf("a live series = %v", tags)
	}

	// Open ended: only a lower bound, then only an upper bound.
	got, _ = f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{From: ts.Ptr("2026-03-01")})
	if got.Added != 1 {
		t.Errorf("from only = %+v, want the late expense", got)
	}
	got, _ = f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{To: ts.Ptr("2026-01-31")})
	if got.Added != 2 {
		t.Errorf("to only = %+v, want the early expense and the ended series", got)
	}
}

func TestApplyTagRulesValidation(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	for name, in := range map[string]dto.ApplyTagRulesRequestDTO{
		"bad from":       {From: ts.Ptr("01/02/2026")},
		"bad to":         {To: ts.Ptr("2026-13-01")},
		"to before from": {From: ts.Ptr("2026-02-01"), To: ts.Ptr("2026-01-01")},
	} {
		if _, err := f.apply.Execute(ctx, in); !isValidation(err) {
			t.Errorf("%s = %v, want validation error", name, err)
		}
	}
	// No 10-year cap: it is a write over the user's own data.
	if _, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{From: ts.Ptr("1990-01-01"), To: ts.Ptr("2026-01-01")}); err != nil {
		t.Errorf("a long range: %v", err)
	}
}

func TestApplyTagRulesRespectsManualDismissedAndDisabled(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	manual, dismissed, ruleTag := f.tag(t, ctx, "manual", false), f.tag(t, ctx, "dismissed", false), f.tag(t, ctx, "ruleTag", false)
	id := f.expense(t, ctx, "uber", "2026-01-10")
	item := entityItem(t, f, user, id)

	rule := f.mustCreate(t, ctx, "r", "uber", manual, dismissed, ruleTag)
	// manual is set by hand with a share-less manual tag; dismissed is added then removed.
	if _, err := f.tagger.Set(ctx, user, item, []appdto.TagRefDTO{ref(manual, nil), ref(dismissed, nil)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.tagger.Set(ctx, user, item, []appdto.TagRefDTO{ref(manual, nil)}); err != nil {
		t.Fatal(err)
	}

	got, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if err != nil || got != (dto.ApplyTagRulesResponseDTO{Added: 1}) {
		t.Fatalf("apply = %+v, %v; want only ruleTag added", got, err)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedExpense, id); !slices.Equal(tags, []string{"manual:MANUAL", "ruleTag:RULE"}) {
		t.Errorf("tags = %v", tags)
	}

	// Once the rule is disabled, applying removes its tags and leaves the manual one.
	if _, err := f.update.Execute(ctx, dto.UpdateTagRuleRequestDTO{ID: rule.ID, Enabled: ts.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
	got, _ = f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if got.Removed != 1 {
		t.Errorf("apply after disabling = %+v", got)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedExpense, id); !slices.Equal(tags, []string{"manual:MANUAL"}) {
		t.Errorf("tags = %v", tags)
	}
}

func TestApplyTagRulesCountsUpdates(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	lu := f.tag(t, ctx, "Luiza", true)
	rule := f.mustCreate(t, ctx, "r", "uber", lu)
	id := f.expense(t, ctx, "uber", "2026-01-10")
	_, _ = f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if _, err := f.update.Execute(ctx, dto.UpdateTagRuleRequestDTO{ID: rule.ID, Actions: &[]appdto.TagRefDTO{ref(lu, percent("25"))}}); err != nil {
		t.Fatal(err)
	}
	got, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if err != nil || got != (dto.ApplyTagRulesResponseDTO{Updated: 1}) {
		t.Errorf("apply = %+v, %v", got, err)
	}
	_ = id
}

func TestApplyTagRulesSkipsOverflow(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	lu, ze := f.tag(t, ctx, "Luiza", true), f.tag(t, ctx, "Ze", true)
	_, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{Name: "a", Priority: ts.Ptr(1),
		Conditions: &dto.RuleConditionsDTO{Description: contains("uber")}, Actions: []appdto.TagRefDTO{ref(lu, percent("60"))}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{Name: "b", Priority: ts.Ptr(2),
		Conditions: &dto.RuleConditionsDTO{Description: contains("uber")}, Actions: []appdto.TagRefDTO{ref(ze, percent("50"))}})
	if err != nil {
		t.Fatal(err)
	}
	id := f.expense(t, ctx, "uber", "2026-01-10")
	got, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if err != nil || got.Added != 1 {
		t.Fatalf("apply = %+v, %v", got, err)
	}
	if tags := f.tagsOf(t, ctx, valueobject.TaggedExpense, id); !slices.Equal(tags, []string{"Luiza:RULE"}) {
		t.Errorf("tags = %v", tags)
	}
}

func TestApplyTagRulesLeavesOtherUsersAlone(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	f.mustCreate(t, ctx, "r", "uber", f.tag(t, ctx, "a", false))
	theirs := f.expense(t, other, "uber", "2026-01-10")
	got, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if err != nil || got != (dto.ApplyTagRulesResponseDTO{}) {
		t.Errorf("apply = %+v, %v", got, err)
	}
	if tags := f.tagsOf(t, other, valueobject.TaggedExpense, theirs); len(tags) != 0 {
		t.Errorf("another user's expense got %v", tags)
	}
}

// entityItem builds the tagging.Item of the stored expense with the given ID.
func entityItem(t *testing.T, f fixture, user valueobject.ID, id valueobject.ID) tagging.Item {
	t.Helper()
	e, err := f.repos.Expenses.FindByID(context.Background(), user, id)
	if err != nil {
		t.Fatal(err)
	}
	return tagging.ExpenseItem(e.Expense)
}
