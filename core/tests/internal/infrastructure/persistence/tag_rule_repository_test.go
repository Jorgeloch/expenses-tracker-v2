package persistence_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestTagRuleRepositoryRoundTrip(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRuleRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	account := storedAccount(t, db, ctx, me)
	card, _ := entity.NewCard(account, "9420", "")
	if err := (persistence.CardRepository{DB: db}).Create(ctx, card); err != nil {
		t.Fatal(err)
	}
	lu, ze, plain := storedTag(t, db, ctx, me, "Luiza", true), storedTag(t, db, ctx, me, "Ze", true), storedTag(t, db, ctx, me, "plain", false)

	cond, _ := valueobject.NewDescriptionCondition("STARTS_WITH", "DL *Uber")
	rule := storedRule(t, db, ctx, me, func(d *entity.TagRuleDetails) {
		d.Priority, d.AppliesTo = ptr(4), ptr(valueobject.RuleOnExpense)
		d.Conditions = &entity.RuleConditions{BankAccountID: &account.ID, CardID: &card.ID, Description: &cond}
	},
		entity.RuleAction{TagID: ze.ID, Share: amountShare(t, 4000)},
		entity.RuleAction{TagID: plain.ID},
		entity.RuleAction{TagID: lu.ID, Share: percentShare(t, 3333)},
	)

	got, err := repo.FindByID(ctx, me.ID, rule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, rule) {
		t.Errorf("round trip changed the rule:\n got %+v\nwant %+v", got, rule)
	}
	if got.Actions[0].Share == nil || got.Actions[0].Share.Amount == nil || got.Actions[0].Share.Amount.Cents != 4000 || got.Actions[2].Share.Bps != 3333 {
		t.Errorf("action shares lost: %+v", got.Actions)
	}
}

func ptr[T any](v T) *T { return &v }

func TestTagRuleRepositoryListing(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRuleRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	ctx2, you := ownerContext(t, db, "you@example.com")
	tag := storedTag(t, db, ctx, me, "t", false)
	theirTag := storedTag(t, db, ctx2, you, "t", false)
	act := entity.RuleAction{TagID: tag.ID}

	second := storedRule(t, db, ctx, me, func(d *entity.TagRuleDetails) { d.Priority = ptr(2) }, act)
	firstOlder := storedRule(t, db, ctx, me, func(d *entity.TagRuleDetails) { d.Priority = ptr(1) }, act)
	firstNewer := storedRule(t, db, ctx, me, func(d *entity.TagRuleDetails) { d.Priority = ptr(1) }, act)
	disabled := storedRule(t, db, ctx, me, func(d *entity.TagRuleDetails) { d.Enabled, d.Actions = ptr(false), &[]entity.RuleAction{} })
	storedRule(t, db, ctx2, you, nil, entity.RuleAction{TagID: theirTag.ID})

	all, err := repo.ListByUser(ctx, me.ID, repository.All)
	if err != nil || all.Total != 4 {
		t.Fatalf("ListByUser = %+v, %v", all, err)
	}
	var ids []valueobject.ID
	for _, r := range all.Items {
		ids = append(ids, r.ID)
	}
	if want := []valueobject.ID{disabled.ID, firstOlder.ID, firstNewer.ID, second.ID}; !slices.Equal(ids, want) {
		t.Errorf("order = %v, want priority then age", ids)
	}
	page, _ := repo.ListByUser(ctx, me.ID, repository.Page{Offset: 3, Limit: 2})
	if page.Total != 4 || len(page.Items) != 1 || page.Items[0].ID != second.ID {
		t.Errorf("page = %+v", page)
	}

	enabled, err := repo.ListEnabled(ctx, me.ID)
	if err != nil || len(enabled) != 3 {
		t.Errorf("ListEnabled = %d rules, %v; want 3", len(enabled), err)
	}
	if _, err := repo.FindByID(ctx, you.ID, second.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's rule: %v", err)
	}
}

func TestTagRuleRepositoryListByTag(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRuleRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	a, b := storedTag(t, db, ctx, me, "a", false), storedTag(t, db, ctx, me, "b", false)
	withA := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: a.ID})
	storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: b.ID})
	both := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: a.ID}, entity.RuleAction{TagID: b.ID})

	got, err := repo.ListByTag(ctx, me.ID, a.ID)
	if err != nil || len(got) != 2 || got[0].ID != withA.ID || got[1].ID != both.ID {
		t.Fatalf("ListByTag = %+v, %v", got, err)
	}
	// Only live actions count: after the rule stops giving a, it isn't listed.
	both.RemoveTag(a.ID)
	if err := repo.Update(ctx, both); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.ListByTag(ctx, me.ID, a.ID)
	if len(got) != 1 || got[0].ID != withA.ID {
		t.Errorf("ListByTag after removal = %+v", got)
	}
}

func TestTagRuleRepositoryUpdateReplacesActions(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRuleRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	lu, plain := storedTag(t, db, ctx, me, "Luiza", true), storedTag(t, db, ctx, me, "plain", false)
	rule := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: lu.ID, Share: percentShare(t, 5000)}, entity.RuleAction{TagID: plain.ID})

	cond, _ := valueobject.NewDescriptionCondition("EQUALS", "ifood")
	if err := rule.Change(entity.TagRuleDetails{
		Name: ptr("renamed"), Priority: ptr(9), Enabled: ptr(true), AppliesTo: ptr(valueobject.RuleOnIncome),
		Conditions: &entity.RuleConditions{Description: &cond},
		// The tag removed above can be given again, with another share.
		Actions: &[]entity.RuleAction{{TagID: plain.ID}, {TagID: lu.ID, Share: amountShare(t, 100)}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, rule); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindByID(ctx, me.ID, rule.ID)
	if !reflect.DeepEqual(got, rule) {
		t.Errorf("after update:\n got %+v\nwant %+v", got, rule)
	}
	var live, dead int64
	db.Raw("SELECT count(*) FROM tag_rule_actions WHERE rule_id = ? AND deleted_at IS NULL", rule.ID.Value).Scan(&live)
	db.Raw("SELECT count(*) FROM tag_rule_actions WHERE rule_id = ? AND deleted_at IS NOT NULL", rule.ID.Value).Scan(&dead)
	if live != 2 || dead != 2 {
		t.Errorf("live/soft-deleted actions = %d/%d, want 2/2", live, dead)
	}
	missing := rule
	missing.ID, _ = valueobject.GenerateID()
	if err := repo.Update(ctx, missing); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("Update of an unknown rule: %v", err)
	}
}

func TestTagRuleRepositorySoftDelete(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRuleRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	tag := storedTag(t, db, ctx, me, "t", false)
	rule := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: tag.ID})

	if err := repo.SoftDelete(ctx, me.ID, rule.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, me.ID, rule.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleted rule still visible: %v", err)
	}
	var live int64
	db.Raw("SELECT count(*) FROM tag_rule_actions WHERE rule_id = ? AND deleted_at IS NULL", rule.ID.Value).Scan(&live)
	if live != 0 {
		t.Errorf("%d actions left after deleting the rule", live)
	}
	if by := deletedBy(t, db, "tag_rules", rule.ID.Value); by == nil || *by != me.ID.Value {
		t.Errorf("deleted_by = %v", by)
	}
	if err := repo.SoftDelete(ctx, me.ID, rule.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("second delete: %v", err)
	}
}

func TestTagRuleRepositoryDeleteByAccountAndCard(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRuleRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	ctx2, you := ownerContext(t, db, "you@example.com")
	acc, other := storedAccount(t, db, ctx, me), storedAccount(t, db, ctx, me)
	c1, _ := entity.NewCard(acc, "1111", "")
	c2, _ := entity.NewCard(acc, "2222", "")
	cards := persistence.CardRepository{DB: db}
	_ = cards.Create(ctx, c1)
	_ = cards.Create(ctx, c2)
	tag := storedTag(t, db, ctx, me, "t", false)
	act := entity.RuleAction{TagID: tag.ID}
	on := func(c entity.RuleConditions) func(*entity.TagRuleDetails) {
		return func(d *entity.TagRuleDetails) { d.Conditions = &c }
	}

	onAcc := storedRule(t, db, ctx, me, on(entity.RuleConditions{BankAccountID: &acc.ID}), act)
	onC1 := storedRule(t, db, ctx, me, on(entity.RuleConditions{BankAccountID: &acc.ID, CardID: &c1.ID}), act)
	onC2 := storedRule(t, db, ctx, me, on(entity.RuleConditions{BankAccountID: &acc.ID, CardID: &c2.ID}), act)
	onOther := storedRule(t, db, ctx, me, on(entity.RuleConditions{BankAccountID: &other.ID}), act)
	byText := storedRule(t, db, ctx, me, nil, act)

	// A card delete removes only the rules on that card, and reports them.
	ids, err := repo.DeleteByCard(ctx, me.ID, c1.ID)
	if err != nil || len(ids) != 1 || ids[0] != onC1.ID {
		t.Fatalf("DeleteByCard = %v, %v", ids, err)
	}
	// Another user can't delete mine.
	if ids, err := repo.DeleteByBankAccount(ctx2, you.ID, acc.ID); err != nil || len(ids) != 0 {
		t.Fatalf("DeleteByBankAccount as another user = %v, %v", ids, err)
	}
	ids, err = repo.DeleteByBankAccount(ctx, me.ID, acc.ID)
	if err != nil || len(ids) != 2 || !slices.Contains(ids, onAcc.ID) || !slices.Contains(ids, onC2.ID) {
		t.Fatalf("DeleteByBankAccount = %v, %v", ids, err)
	}
	left, _ := repo.ListByUser(ctx, me.ID, repository.All)
	if left.Total != 2 {
		t.Fatalf("%d rules left, want the other account's and the text one", left.Total)
	}
	for _, r := range left.Items {
		if r.ID != onOther.ID && r.ID != byText.ID {
			t.Errorf("unexpected rule left: %+v", r)
		}
	}
	var live int64
	db.Raw("SELECT count(*) FROM tag_rule_actions WHERE rule_id IN (?, ?, ?) AND deleted_at IS NULL", onAcc.ID.Value, onC1.ID.Value, onC2.ID.Value).Scan(&live)
	if live != 0 {
		t.Errorf("%d actions left on deleted rules", live)
	}
}

func TestTagRuleTableRejectsInvalidShapes(t *testing.T) {
	db := openTestDB(t)
	ctx, me := ownerContext(t, db, "me@example.com")
	acc := storedAccount(t, db, ctx, me)
	card, _ := entity.NewCard(acc, "1111", "")
	_ = (persistence.CardRepository{DB: db}).Create(ctx, card)
	tag := storedTag(t, db, ctx, me, "t", false)
	rule := storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: tag.ID})
	u := me.ID.Value

	rules := []struct{ name, sql string }{
		{"no condition", `INSERT INTO tag_rules (id, user_id, name) VALUES (gen_random_uuid(), ?, 'x')`},
		{"card without account", `INSERT INTO tag_rules (id, user_id, name, card_id) VALUES (gen_random_uuid(), ?, 'x', '` + card.ID.String() + `')`},
		{"partial description", `INSERT INTO tag_rules (id, user_id, name, description_op) VALUES (gen_random_uuid(), ?, 'x', 'CONTAINS')`},
		{"empty applies_to", `INSERT INTO tag_rules (id, user_id, name, applies_to, bank_account_id) VALUES (gen_random_uuid(), ?, 'x', '', '` + acc.ID.String() + `')`},
	}
	for _, c := range rules {
		if err := db.Exec(c.sql, u).Error; err == nil {
			t.Errorf("%s should be refused by a CHECK", c.name)
		}
	}
	for _, c := range []struct{ name, cols, vals string }{
		{"two shares", "share_bps, share_amount_cents", "5000, 100"},
		{"bps 0", "share_bps", "0"},
		{"bps 10001", "share_bps", "10001"},
	} {
		err := db.Exec("INSERT INTO tag_rule_actions (id, rule_id, tag_id, position, "+c.cols+") VALUES (gen_random_uuid(), ?, ?, 7, "+c.vals+")",
			rule.ID.Value, tag.ID.Value).Error
		if err == nil {
			t.Errorf("action with %s should be refused by a CHECK", c.name)
		}
	}
}
