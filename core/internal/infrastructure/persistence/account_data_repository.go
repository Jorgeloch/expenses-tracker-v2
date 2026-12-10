package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// ownedTable describes one table of user data for the erasure: which rows belong to the
// user (@user is the user's ID) and which free text to replace. Add every new table here
// (TestAccountDataCoversEveryTable fails until it is), and to purgeOrder.
type ownedTable struct {
	name  string
	owner string
	// scrub are "column = value" assignments that replace the free text; the values keep
	// the table's constraints valid.
	scrub string
}

// erasure lists the tables in the order Erase processes them: imports before their rows
// (so a concurrent import job finds its import deleted before it can store rows).
var erasure = []ownedTable{
	// Ends every session of the user (the refresh tokens can't renew anything afterwards).
	{"refresh_tokens", "user_id = @user", "revoked_at = COALESCE(revoked_at, now())"},
	{"invoice_imports", "user_id = @user", "file_name = '', error = CASE WHEN error IS NULL THEN NULL ELSE '' END"},
	{"invoice_import_rows", "import_id IN (SELECT id FROM invoice_imports WHERE user_id = @user)", "description = '', card_digits = NULL"},
	{"tag_assignments", "user_id = @user", ""},
	{"tag_rule_actions", "rule_id IN (SELECT id FROM tag_rules WHERE user_id = @user)", ""},
	{"tag_rules", "user_id = @user", "name = 'erased', " +
		"description_value = CASE WHEN description_value IS NULL THEN NULL ELSE '' END, " +
		"description_normalized = CASE WHEN description_normalized IS NULL THEN NULL ELSE '' END"},
	{"tags", "user_id = @user", "name = 'erased', color = ''"},
	{"installments", "expense_id IN (SELECT id FROM expenses WHERE user_id = @user)", ""},
	{"expenses", "user_id = @user", "description = ''"},
	{"occurrence_overrides", "income_id IN (SELECT id FROM incomes WHERE user_id = @user) " +
		"OR recurring_expense_id IN (SELECT id FROM recurring_expenses WHERE user_id = @user)", ""},
	{"incomes", "user_id = @user", "description = ''"},
	{"recurring_expenses", "user_id = @user", "description = ''"},
	{"cards", "user_id = @user", "nickname = '', last_digits = '0000'"},
	{"bank_accounts", "user_id = @user", "nickname = ''"},
}

// purgeOrder is the order the rows are hard-deleted in, children before the rows they
// reference (users last).
var purgeOrder = []string{
	"refresh_tokens", "tag_assignments", "tag_rule_actions", "tag_rules", "tags", "invoice_import_rows", "installments",
	"occurrence_overrides", "expenses", "invoice_imports", "incomes", "recurring_expenses", "cards", "bank_accounts",
}

// AccountDataRepository implements repository.IAccountDataRepository with raw SQL, since it
// must also reach rows that are already soft-deleted, in every table.
type AccountDataRepository struct {
	DB *gorm.DB
}

// Erase implements repository.IAccountDataRepository. Rows are soft-deleted in place (the
// original deleted_at/deleted_by of earlier deletions are kept) and every change is stamped
// with the acting user, NULL for the operator command.
func (r AccountDataRepository) Erase(ctx context.Context, userID valueobject.ID) error {
	return conn(ctx, r.DB).Transaction(func(tx *gorm.DB) error {
		// Inserts of the user take a key-share lock on this row through their foreign key,
		// so they wait for the erasure instead of slipping rows in half way.
		if err := lockUser(tx, userID); err != nil {
			return err
		}
		var by any
		if id, ok := actor.From(ctx); ok {
			by = id.Value
		}
		for _, t := range erasure {
			set := "deleted_at = COALESCE(deleted_at, now()), deleted_by = COALESCE(deleted_by, CAST(@actor AS uuid)), " +
				"updated_at = now(), updated_by = CAST(@actor AS uuid)"
			if t.scrub != "" {
				set += ", " + t.scrub
			}
			err := tx.Exec("UPDATE "+t.name+" SET "+set+" WHERE "+t.owner,
				sql.Named("user", userID.Value), sql.Named("actor", by)).Error
			if err != nil {
				return fmt.Errorf("erasing %s: %w", t.name, err)
			}
		}
		return nil
	})
}

// ListDeletedUsers implements repository.IAccountDataRepository.
func (r AccountDataRepository) ListDeletedUsers(ctx context.Context, before time.Time) ([]valueobject.ID, error) {
	var ids []uuidValue
	err := conn(ctx, r.DB).Raw(
		"SELECT id FROM users WHERE deleted_at IS NOT NULL AND deleted_at < ? ORDER BY deleted_at, id", before.UTC(),
	).Scan(&ids).Error
	if err != nil {
		return nil, err
	}
	out := make([]valueobject.ID, len(ids))
	for i, id := range ids {
		out[i] = valueobject.IDFromUUID(id)
	}
	return out, nil
}

// Purge implements repository.IAccountDataRepository. It is the only hard delete in the
// system.
func (r AccountDataRepository) Purge(ctx context.Context, userID valueobject.ID) error {
	return conn(ctx, r.DB).Transaction(func(tx *gorm.DB) error {
		var deleted struct{ DeletedAt *time.Time }
		res := tx.Raw("SELECT deleted_at FROM users WHERE id = ? FOR UPDATE", userID.Value).Scan(&deleted)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("%w: user", domainerr.ErrNotFound)
		}
		if deleted.DeletedAt == nil {
			return fmt.Errorf("%w: the account is still active", domainerr.ErrConflict)
		}

		owners := map[string]string{}
		for _, t := range erasure {
			owners[t.name] = t.owner
		}
		for _, table := range purgeOrder {
			if err := tx.Exec("DELETE FROM "+table+" WHERE "+owners[table], sql.Named("user", userID.Value)).Error; err != nil {
				return fmt.Errorf("purging %s: %w", table, err)
			}
		}
		return tx.Exec("DELETE FROM users WHERE id = ?", userID.Value).Error
	})
}

// lockUser locks the users row (deleted or not); ErrNotFound when there is none.
func lockUser(tx *gorm.DB, userID valueobject.ID) error {
	res := tx.Exec("SELECT 1 FROM users WHERE id = ? FOR UPDATE", userID.Value)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("%w: user", domainerr.ErrNotFound)
	}
	return nil
}
