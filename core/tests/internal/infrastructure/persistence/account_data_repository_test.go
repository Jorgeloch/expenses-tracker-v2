package persistence_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

// ownedRows maps every table that holds user data to the SQL selecting the IDs of one
// user's rows (the user is the named argument @u, see userArg).
// TestAccountDataCoversEveryTable compares its keys with persistence.Models().
var ownedRows = map[string]string{
	"bank_accounts":        "SELECT id FROM bank_accounts WHERE user_id = @u",
	"cards":                "SELECT id FROM cards WHERE user_id = @u",
	"expenses":             "SELECT id FROM expenses WHERE user_id = @u",
	"installments":         "SELECT id FROM installments WHERE expense_id IN (SELECT id FROM expenses WHERE user_id = @u)",
	"incomes":              "SELECT id FROM incomes WHERE user_id = @u",
	"recurring_expenses":   "SELECT id FROM recurring_expenses WHERE user_id = @u",
	"occurrence_overrides": "SELECT id FROM occurrence_overrides WHERE income_id IN (SELECT id FROM incomes WHERE user_id = @u) OR recurring_expense_id IN (SELECT id FROM recurring_expenses WHERE user_id = @u)",
	"invoice_imports":      "SELECT id FROM invoice_imports WHERE user_id = @u",
	"invoice_import_rows":  "SELECT id FROM invoice_import_rows WHERE import_id IN (SELECT id FROM invoice_imports WHERE user_id = @u)",
	"tags":                 "SELECT id FROM tags WHERE user_id = @u",
	"tag_rules":            "SELECT id FROM tag_rules WHERE user_id = @u",
	"tag_rule_actions":     "SELECT id FROM tag_rule_actions WHERE rule_id IN (SELECT id FROM tag_rules WHERE user_id = @u)",
	"tag_assignments":      "SELECT id FROM tag_assignments WHERE user_id = @u",
	"refresh_tokens":       "SELECT id FROM refresh_tokens WHERE user_id = @u",
}

// scrubbed maps a table to the SQL condition that holds on a row whose free text is erased.
var scrubbed = map[string]string{
	"bank_accounts":       "nickname = ''",
	"cards":               "nickname = '' AND last_digits = '0000'",
	"expenses":            "description = ''",
	"incomes":             "description = ''",
	"recurring_expenses":  "description = ''",
	"invoice_imports":     "file_name = '' AND (error IS NULL OR error = '')",
	"invoice_import_rows": "description = '' AND card_digits IS NULL",
	"tags":                "name = 'erased' AND color = ''",
	"tag_rules":           "name = 'erased' AND coalesce(description_value, '') = '' AND coalesce(description_normalized, '') = ''",
	"refresh_tokens":      "revoked_at IS NOT NULL",
}

var earlierDeletion = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

func TestAccountDataCoversEveryTable(t *testing.T) {
	var models []string
	for _, m := range persistence.Models() {
		table := m.(interface{ TableName() string }).TableName()
		if table != "users" && table != "banks" {
			models = append(models, table)
		}
	}
	var covered []string
	for table := range ownedRows {
		covered = append(covered, table)
	}
	sort.Strings(models)
	sort.Strings(covered)
	if !reflect.DeepEqual(models, covered) {
		t.Fatalf("tables of persistence.Models() and the erasure test differ (a new table needs an entry in the erasure, the purge and this test):\n models  %v\n covered %v", models, covered)
	}
	for table := range scrubbed {
		if _, ok := ownedRows[table]; !ok {
			t.Errorf("scrubbed has an unknown table %q", table)
		}
	}
}

// seededAccount stores one row in every table of the user (and returns who they are).
type seededAccount struct {
	ctx  context.Context
	user entity.User
}

func seedAccount(t *testing.T, db *gorm.DB, email string) seededAccount {
	t.Helper()
	ctx, me := ownerContext(t, db, email)
	account, err := entity.NewBankAccount(me.ID, "nubank", "My secret nickname", 1, 9)
	if err != nil {
		t.Fatal(err)
	}
	if err := (persistence.BankAccountRepository{DB: db}).Create(ctx, account); err != nil {
		t.Fatal(err)
	}
	card, _ := entity.NewCard(account, "9420", "Wallet card")
	if err := (persistence.CardRepository{DB: db}).Create(ctx, card); err != nil {
		t.Fatal(err)
	}

	// A credit expense in two installments, a cash one deleted before.
	credit, _ := entity.NewCreditExpense(account, &card, entity.ExpenseDetails{Description: "Notebook from Maria", Amount: vo.NewMoney(20000), Date: day(2026, 10, 5)}, 2)
	installments, _ := service.GenerateInstallments(credit, account)
	expenses := persistence.ExpenseRepository{DB: db}
	if err := expenses.Create(ctx, credit, installments); err != nil {
		t.Fatal(err)
	}
	old := storedExpense(t, db, ctx, me, "Bought long ago", day(2025, 1, 1))
	markDeletedEarlier(t, db, "expenses", old.ID.Value)

	// Incomes: standalone and recurring, the latter with an override. Recurring expense with one.
	standalone, _ := entity.NewStandaloneIncome(me.ID, "Gift", vo.NewMoney(5000), day(2026, 3, 1))
	rule, _ := vo.NewRecurrence(vo.Monthly, 1, day(2026, 1, 5), nil)
	salary, _ := entity.NewRecurringIncome(me.ID, "Salary", vo.NewMoney(500000), rule)
	incomes := persistence.IncomeRepository{DB: db}
	for _, in := range []entity.Income{standalone, salary} {
		if err := incomes.Create(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	sub, _ := entity.NewRecurringExpense(me.ID, "Streaming", vo.NewMoney(3990), rule, entity.RecurringExpenseCharge{Account: &account, Card: &card})
	if err := (persistence.RecurringExpenseRepository{DB: db}).Create(ctx, sub); err != nil {
		t.Fatal(err)
	}
	overrides := persistence.OccurrenceOverrideRepository{DB: db}
	skip, _ := entity.NewOccurrenceOverride(entity.OverrideOfIncome, salary.ID, rule, day(2026, 3, 5), nil, true)
	skipSub, _ := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, sub.ID, rule, day(2026, 3, 5), nil, true)
	for _, o := range []entity.OccurrenceOverride{skip, skipSub} {
		if err := overrides.Save(ctx, o); err != nil {
			t.Fatal(err)
		}
	}

	// Imports: a FAILED one with an error text, a CONCLUDED one with rows.
	imports := persistence.InvoiceImportRepository{DB: db}
	failed, _ := entity.NewInvoiceImport(account, "statement of Maria.pdf", nil, time.Now())
	concluded, _ := entity.NewInvoiceImport(account, "other.pdf", nil, time.Now())
	for _, imp := range []entity.InvoiceImport{failed, concluded} {
		if err := imports.Create(ctx, imp); err != nil {
			t.Fatal(err)
		}
	}
	_ = failed.Fail("could not read the line of Maria")
	if err := imports.Update(ctx, failed); err != nil {
		t.Fatal(err)
	}
	_ = concluded.StartExtracting()
	_ = imports.Update(ctx, concluded)
	_ = concluded.StartProcessing()
	_ = imports.Update(ctx, concluded)
	_ = concluded.Conclude(vo.YearMonth{Year: 2026, Month: time.November}, []entity.InvoiceRow{
		{Position: 0, Match: vo.Missing, Line: vo.InvoiceLine{Bank: "nubank", Date: day(2026, 10, 5), Amount: vo.NewMoney(1990),
			Description: "PIX Maria Silva", CardDigits: "9420", Kind: vo.Purchase}},
	})
	if err := imports.Update(ctx, concluded); err != nil {
		t.Fatal(err)
	}

	// Tags: a person, a plain one, a deleted one; a rule with a description; assignments.
	maria := storedTag(t, db, ctx, me, "Maria", true)
	plain := storedTag(t, db, ctx, me, "Food", false)
	gone := storedTag(t, db, ctx, me, "Old tag", false)
	markDeletedEarlier(t, db, "tags", gone.ID.Value)
	storedRule(t, db, ctx, me, nil, entity.RuleAction{TagID: maria.ID})
	assignments := persistence.TagAssignmentRepository{DB: db}
	manual := assignment(t, me, vo.TaggedExpense, credit.ID, maria.ID, vo.TagManual, nil, percentShare(t, 5000))
	dismissed := assignment(t, me, vo.TaggedExpense, credit.ID, plain.ID, vo.TagManual, nil, nil)
	create(t, ctx, assignments, manual, dismissed)
	if err := assignments.Remove(ctx, me.ID, []vo.ID{dismissed.ID}, true); err != nil {
		t.Fatal(err)
	}

	// A live session: the erasure must revoke its refresh token.
	family, _ := vo.GenerateID()
	refresh, err := entity.NewRefreshToken(me.ID, family, "hash-of-"+email, time.Now(), time.Hour, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := (persistence.RefreshTokenRepository{DB: db}).Create(ctx, refresh); err != nil {
		t.Fatal(err)
	}
	return seededAccount{ctx: ctx, user: me}
}

func markDeletedEarlier(t *testing.T, db *gorm.DB, table string, id uuid.UUID) {
	t.Helper()
	if err := db.Exec("UPDATE "+table+" SET deleted_at = ?, deleted_by = ? WHERE id = ?", earlierDeletion, uuid.Nil, id).Error; err != nil {
		t.Fatal(err)
	}
}

func eraseIn(t *testing.T, db *gorm.DB, ctx context.Context, id vo.ID) {
	t.Helper()
	err := persistence.TxManager{DB: db}.WithinTx(ctx, func(ctx context.Context) error {
		return persistence.AccountDataRepository{DB: db}.Erase(ctx, id)
	})
	if err != nil {
		t.Fatalf("Erase: %v", err)
	}
}

// snapshot returns every row of the user's tables as JSON, keyed by table and ID.
func snapshot(t *testing.T, db *gorm.DB, id vo.ID, drop ...string) map[string]map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]map[string]any{}
	for table, owned := range ownedRows {
		var rows []struct {
			ID   string
			Data []byte
		}
		sql := "SELECT id::text AS id, to_jsonb(t) AS data FROM " + table + " t WHERE id IN (" + owned + ") ORDER BY id"
		if err := db.Raw(sql, userArg(id)).Scan(&rows).Error; err != nil {
			t.Fatalf("snapshot %s: %v", table, err)
		}
		out[table] = map[string]map[string]any{}
		for _, r := range rows {
			var m map[string]any
			if err := json.Unmarshal(r.Data, &m); err != nil {
				t.Fatal(err)
			}
			for _, k := range drop {
				delete(m, k)
			}
			out[table][r.ID] = m
		}
	}
	return out
}

func TestAccountDataErase(t *testing.T) {
	db := openTestDB(t)
	a := seedAccount(t, db, "a@example.com")
	b := seedAccount(t, db, "b@example.com")

	// Every table has data for the user, or this test proves nothing.
	before := snapshot(t, db, a.user.ID)
	for table, rows := range before {
		if len(rows) == 0 {
			t.Fatalf("seed has no row of A in %s", table)
		}
	}
	bBefore := snapshot(t, db, b.user.ID)

	eraseIn(t, db, a.ctx, a.user.ID)

	after := snapshot(t, db, a.user.ID)
	for table, rows := range after {
		for id, row := range rows {
			if row["deleted_at"] == nil {
				t.Errorf("%s %s: not soft-deleted", table, id)
			}
			if was := before[table][id]; was["deleted_at"] != nil {
				// Deleted earlier: when and who stay.
				if row["deleted_at"] != was["deleted_at"] || row["deleted_by"] != was["deleted_by"] {
					t.Errorf("%s %s: an earlier deletion changed: %v/%v -> %v/%v", table, id, was["deleted_at"], was["deleted_by"], row["deleted_at"], row["deleted_by"])
				}
			} else if row["deleted_by"] != a.user.ID.String() {
				t.Errorf("%s %s: deleted_by = %v, want the acting user", table, id, row["deleted_by"])
			}
			if row["updated_by"] != a.user.ID.String() {
				t.Errorf("%s %s: updated_by = %v, want the acting user", table, id, row["updated_by"])
			}
		}
	}
	for table, cond := range scrubbed {
		var left int64
		db.Raw("SELECT count(*) FROM "+table+" WHERE id IN ("+ownedRows[table]+") AND NOT ("+cond+")", userArg(a.user.ID)).Scan(&left)
		if left != 0 {
			t.Errorf("%s: %d rows still hold free text", table, left)
		}
	}
	if !reflect.DeepEqual(snapshot(t, db, b.user.ID), bBefore) {
		t.Error("Erase(A) changed rows of B")
	}

	// A second erasure succeeds and changes nothing (the update stamps aside).
	stable := snapshot(t, db, a.user.ID, "updated_at")
	eraseIn(t, db, a.ctx, a.user.ID)
	if !reflect.DeepEqual(snapshot(t, db, a.user.ID, "updated_at"), stable) {
		t.Error("a second Erase changed the data")
	}
}

func TestAccountDataEraseWithoutActor(t *testing.T) {
	db := openTestDB(t)
	a := seedAccount(t, db, "a@example.com")
	before := snapshot(t, db, a.user.ID)

	eraseIn(t, db, context.Background(), a.user.ID)

	for table, rows := range snapshot(t, db, a.user.ID) {
		for id, row := range rows {
			if row["updated_by"] != nil {
				t.Errorf("%s %s: updated_by = %v, want NULL for the operator", table, id, row["updated_by"])
			}
			if before[table][id]["deleted_at"] == nil && row["deleted_by"] != nil {
				t.Errorf("%s %s: deleted_by = %v, want NULL for the operator", table, id, row["deleted_by"])
			}
			if row["deleted_at"] == nil {
				t.Errorf("%s %s: not soft-deleted", table, id)
			}
		}
	}
}

func TestAccountDataEraseUnknownUser(t *testing.T) {
	db := openTestDB(t)
	id, _ := vo.GenerateID()
	err := persistence.AccountDataRepository{DB: db}.Erase(context.Background(), id)
	if !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("Erase(unknown) = %v, want not found", err)
	}
}

func TestAccountDataPurge(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.AccountDataRepository{DB: db}
	users := persistence.UserRepository{DB: db}
	a := seedAccount(t, db, "a@example.com")
	b := seedAccount(t, db, "b@example.com")
	bBefore := snapshot(t, db, b.user.ID)

	if err := repo.Purge(a.ctx, b.user.ID); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("Purge(live user) = %v, want conflict", err)
	}
	unknown, _ := vo.GenerateID()
	if err := repo.Purge(a.ctx, unknown); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("Purge(unknown) = %v, want not found", err)
	}

	eraseIn(t, db, a.ctx, a.user.ID)
	if err := users.SoftDelete(a.ctx, a.user.ID); err != nil {
		t.Fatal(err)
	}
	err := persistence.TxManager{DB: db}.WithinTx(a.ctx, func(ctx context.Context) error { return repo.Purge(ctx, a.user.ID) })
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}

	for table, rows := range snapshot(t, db, a.user.ID) {
		if len(rows) != 0 {
			t.Errorf("%s: %d rows of A left", table, len(rows))
		}
	}
	var left int64
	db.Raw("SELECT count(*) FROM users WHERE id = ?", a.user.ID.Value).Scan(&left)
	if left != 0 {
		t.Error("the users row is still there")
	}
	if !reflect.DeepEqual(snapshot(t, db, b.user.ID), bBefore) {
		t.Error("Purge(A) changed rows of B")
	}
	var bUsers int64
	db.Raw("SELECT count(*) FROM users WHERE id = ?", b.user.ID.Value).Scan(&bUsers)
	if bUsers != 1 {
		t.Error("B's user row was removed")
	}
}

func TestAccountDataListDeletedUsers(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.AccountDataRepository{DB: db}
	_, live := ownerContext(t, db, "live@example.com")
	_, old := ownerContext(t, db, "old@example.com")
	_, older := ownerContext(t, db, "older@example.com")
	_, recent := ownerContext(t, db, "recent@example.com")
	now := time.Now().UTC()
	for id, at := range map[uuid.UUID]time.Time{
		old.ID.Value: now.Add(-48 * time.Hour), older.ID.Value: now.Add(-72 * time.Hour), recent.ID.Value: now.Add(-time.Hour),
	} {
		if err := db.Exec("UPDATE users SET deleted_at = ? WHERE id = ?", at, id).Error; err != nil {
			t.Fatal(err)
		}
	}

	got, err := repo.ListDeletedUsers(context.Background(), now.Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("ListDeletedUsers: %v", err)
	}
	if want := []vo.ID{older.ID, old.ID}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v (cutoff honoured, oldest first, live user never listed)", got, want)
	}
	all, _ := repo.ListDeletedUsers(context.Background(), now.Add(time.Hour))
	if len(all) != 3 || slices.Contains(all, live.ID) {
		t.Errorf("with a future cutoff got %v, want the 3 deleted users", all)
	}
}

// userArg is the named argument @u of the queries above.
func userArg(id vo.ID) sql.NamedArg { return sql.Named("u", id.Value) }
