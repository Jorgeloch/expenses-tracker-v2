package bankaccount_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteBankAccountCascadesToCards(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.mustCreate(t, ctx)
	account, _ := f.repos.BankAccounts.FindByID(ctx, user, ts.MustID(t, a.ID))
	card, _ := entity.NewCard(account, "9420", "")
	_ = f.repos.Cards.Create(ctx, card)

	if err := f.delete.Execute(ctx, a.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := f.get.Execute(ctx, a.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleted account still visible: %v", err)
	}
	if deleted := f.repos.Cards.Deleted(func(c entity.Card) bool { return c.ID == card.ID }); len(deleted) != 1 {
		t.Error("the account's cards must be soft-deleted with it")
	}
}

func TestDeleteBankAccountWithExpensesConflicts(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.mustCreate(t, ctx)
	account, _ := f.repos.BankAccounts.FindByID(ctx, user, ts.MustID(t, a.ID))
	expense, _ := entity.NewCreditExpense(account, nil, entity.ExpenseDetails{
		Description: "X", Amount: valueobject.NewMoney(100), Date: ts.FixedClock(2026, 11, 1)(),
	}, 1)
	_ = f.repos.Expenses.Create(ctx, expense, nil)

	if err := f.delete.Execute(ctx, a.ID); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("delete with expenses = %v, want conflict", err)
	}
	if _, err := f.get.Execute(ctx, a.ID); err != nil {
		t.Errorf("the account must survive a refused delete: %v", err)
	}
}

// tagRuleOn stores a rule giving a new tag to descriptions containing "x", on the account
// (and card) when given.
func tagRuleOn(t *testing.T, f fixture, ctx context.Context, user valueobject.ID, name string, account *entity.BankAccount, card *entity.Card) (entity.TagRule, entity.Tag) {
	t.Helper()
	tag, _ := entity.NewTag(user, "tag-"+name, "", false)
	_ = f.repos.Tags.Create(ctx, tag)
	cond, _ := valueobject.NewDescriptionCondition("CONTAINS", "x")
	conditions := entity.RuleConditions{Description: &cond}
	if account != nil {
		conditions.BankAccountID = &account.ID
	}
	if card != nil {
		conditions.CardID = &card.ID
	}
	ruleName := "rule"
	r, err := entity.NewTagRule(user, entity.TagRuleDetails{Name: &ruleName, Conditions: &conditions, Actions: &[]entity.RuleAction{{TagID: tag.ID}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.TagRules.Create(ctx, r); err != nil {
		t.Fatal(err)
	}
	return r, tag
}

func TestDeleteBankAccountDeletesItsTagRulesAndKeepsTheirTagsAsManual(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.mustCreate(t, ctx)
	other := f.mustCreate(t, ctx)
	account, _ := f.repos.BankAccounts.FindByID(ctx, user, ts.MustID(t, a.ID))
	otherAccount, _ := f.repos.BankAccounts.FindByID(ctx, user, ts.MustID(t, other.ID))
	card, _ := entity.NewCard(account, "9420", "")
	_ = f.repos.Cards.Create(ctx, card)

	onAccount, tagA := tagRuleOn(t, f, ctx, user, "account", &account, nil)
	onCard, _ := tagRuleOn(t, f, ctx, user, "card", &account, &card)
	elsewhere, _ := tagRuleOn(t, f, ctx, user, "elsewhere", &otherAccount, nil)
	byText, _ := tagRuleOn(t, f, ctx, user, "text", nil, nil)

	item, _ := valueobject.GenerateID()
	ruleID := onAccount.ID
	given, _ := entity.NewTagAssignment(user, valueobject.TaggedExpense, item, tagA.ID, valueobject.TagRule, &ruleID, nil)
	_ = f.repos.TagAssignments.Create(ctx, []entity.TagAssignment{given})

	if err := f.delete.Execute(ctx, a.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	live := func(r entity.TagRule) bool {
		_, err := f.repos.TagRules.FindByID(ctx, user, r.ID)
		return err == nil
	}
	if live(onAccount) || live(onCard) {
		t.Error("the rules with a condition on the account or its card must be deleted")
	}
	if !live(elsewhere) || !live(byText) {
		t.Error("the other rules must be kept")
	}
	got, _ := f.repos.TagAssignments.ListByItems(ctx, user, valueobject.TaggedExpense, []valueobject.ID{item})
	if len(got) != 1 || got[0].Source != valueobject.TagManual || got[0].RuleID != nil {
		t.Errorf("the tags of a deleted rule must become MANUAL, got %+v", got)
	}
}

func TestDeleteBankAccountRefusedKeepsItsTagRules(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.mustCreate(t, ctx)
	account, _ := f.repos.BankAccounts.FindByID(ctx, user, ts.MustID(t, a.ID))
	rule, _ := tagRuleOn(t, f, ctx, user, "refused", &account, nil)
	expense, _ := entity.NewCreditExpense(account, nil, entity.ExpenseDetails{
		Description: "X", Amount: valueobject.NewMoney(100), Date: ts.FixedClock(2026, 11, 1)(),
	}, 1)
	_ = f.repos.Expenses.Create(ctx, expense, nil)

	if err := f.delete.Execute(ctx, a.ID); !errors.Is(err, domainerr.ErrConflict) {
		t.Fatalf("delete = %v, want conflict", err)
	}
	if _, err := f.repos.TagRules.FindByID(ctx, user, rule.ID); err != nil {
		t.Errorf("a refused delete must not delete the rules: %v", err)
	}
}
