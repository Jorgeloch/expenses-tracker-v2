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
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// openTestDB connects, migrates and empties the tables, or skips the test.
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
	if err := db.Exec("TRUNCATE users CASCADE").Error; err != nil {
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
