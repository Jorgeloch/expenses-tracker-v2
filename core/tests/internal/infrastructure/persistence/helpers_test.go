package persistence_test

// Integration tests against a real Postgres. They are skipped unless TEST_DATABASE_URL is
// set, e.g. to the expenses_test database created by docker-compose:
//
//	TEST_DATABASE_URL=postgres://expenses:expenses@localhost:5432/expenses_test?sslmode=disable go test ./tests/internal/infrastructure/persistence/...

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// openTestDB connects, migrates and empties the user data tables (not the seeded banks),
// or skips the test.
func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database integration test")
	}

	db, err := persistence.Open(dsn, logger.Silent)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = persistence.Close(db) })

	if err := persistence.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Exec("TRUNCATE users, bank_accounts, cards, expenses, installments, incomes, recurring_expenses, occurrence_overrides, invoice_imports, invoice_import_rows CASCADE").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return db
}

func newTestUser(t *testing.T, email string) entity.User {
	t.Helper()
	u, err := entity.NewUser("Jorge", email, "hash")
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}
	return u
}

// userRow is a raw read of the users table, deleted rows included, for checking the
// columns the repository doesn't expose (audit columns, anonymized data).
type userRow struct {
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	CreatedBy    *uuid.UUID
	UpdatedAt    time.Time
	UpdatedBy    *uuid.UUID
	DeletedAt    *time.Time
	DeletedBy    *uuid.UUID
}

func readUserRow(t *testing.T, db *gorm.DB, id uuid.UUID) userRow {
	t.Helper()
	var row userRow
	err := db.Raw(`SELECT name, email, password_hash, created_at, created_by, updated_at, updated_by, deleted_at, deleted_by
		FROM users WHERE id = ?`, id).Scan(&row).Error
	if err != nil {
		t.Fatalf("reading user row: %v", err)
	}
	return row
}

// ownerContext stores a user and returns a context acting as them, for tests of tables
// that reference users.
func ownerContext(t *testing.T, db *gorm.DB, email string) (context.Context, entity.User) {
	t.Helper()
	u := newTestUser(t, email)
	ctx := actor.WithUser(context.Background(), u.ID)
	if err := (persistence.UserRepository{DB: db}).Create(ctx, u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return ctx, u
}

// storedAccount stores a Nubank account (closing 1, due 9) for the user.
func storedAccount(t *testing.T, db *gorm.DB, ctx context.Context, u entity.User) entity.BankAccount {
	t.Helper()
	a, err := entity.NewBankAccount(u.ID, "nubank", "Personal", 1, 9)
	if err != nil {
		t.Fatal(err)
	}
	if err := (persistence.BankAccountRepository{DB: db}).Create(ctx, a); err != nil {
		t.Fatalf("create account: %v", err)
	}
	return a
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// deletedBy reads deleted_by of a row of any table, deleted or not.
func deletedBy(t *testing.T, db *gorm.DB, table string, id uuid.UUID) *uuid.UUID {
	t.Helper()
	var row struct{ DeletedBy *uuid.UUID }
	if err := db.Raw("SELECT deleted_by FROM "+table+" WHERE id = ?", id).Scan(&row).Error; err != nil {
		t.Fatalf("reading %s.deleted_by: %v", table, err)
	}
	return row.DeletedBy
}

// storedTag stores a tag for the user.
func storedTag(t *testing.T, db *gorm.DB, ctx context.Context, u entity.User, name string, person bool) entity.Tag {
	t.Helper()
	tag, err := entity.NewTag(u.ID, name, "", person)
	if err != nil {
		t.Fatal(err)
	}
	if err := (persistence.TagRepository{DB: db}).Create(ctx, tag); err != nil {
		t.Fatalf("create tag %q: %v", name, err)
	}
	return tag
}

// storedExpense stores a cash expense for the user.
func storedExpense(t *testing.T, db *gorm.DB, ctx context.Context, u entity.User, description string, d time.Time) entity.Expense {
	t.Helper()
	e, err := entity.NewCashExpense(u.ID, entity.ExpenseDetails{Description: description, Amount: valueobject.NewMoney(1000), Date: d})
	if err != nil {
		t.Fatal(err)
	}
	if err := (persistence.ExpenseRepository{DB: db}).Create(ctx, e, nil); err != nil {
		t.Fatalf("create expense: %v", err)
	}
	return e
}

// storedRule stores a rule with a description condition giving the actions.
func storedRule(t *testing.T, db *gorm.DB, ctx context.Context, u entity.User, mutate func(*entity.TagRuleDetails), actions ...entity.RuleAction) entity.TagRule {
	t.Helper()
	cond, err := valueobject.NewDescriptionCondition("CONTAINS", "uber")
	if err != nil {
		t.Fatal(err)
	}
	name := "rule"
	d := entity.TagRuleDetails{Name: &name, Conditions: &entity.RuleConditions{Description: &cond}, Actions: &actions}
	if mutate != nil {
		mutate(&d)
	}
	r, err := entity.NewTagRule(u.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if err := (persistence.TagRuleRepository{DB: db}).Create(ctx, r); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	return r
}

func percentShare(t *testing.T, bps int) *valueobject.Share {
	t.Helper()
	s, err := valueobject.PercentShare(bps)
	if err != nil {
		t.Fatal(err)
	}
	return &s
}

func amountShare(t *testing.T, cents int64) *valueobject.Share {
	t.Helper()
	s, err := valueobject.AmountShare(valueobject.NewMoney(cents))
	if err != nil {
		t.Fatal(err)
	}
	return &s
}
