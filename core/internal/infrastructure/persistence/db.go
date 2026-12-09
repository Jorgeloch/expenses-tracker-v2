// Package persistence implements the domain repositories with GORM on PostgreSQL.
//
// Domain entities carry no GORM tags: each table has its own model here (embedding
// AuditModel) plus mappers to and from the entity. The schema itself comes from the
// versioned SQL migrations in migrations/, never from AutoMigrate.
package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open connects to Postgres and registers the audit callbacks.
//
// TranslateError makes GORM return gorm.ErrDuplicatedKey for unique-index violations, which
// the repositories turn into domainerr.ErrConflict. Timestamps are generated in UTC.
func Open(dsn string, logLevel logger.LogLevel) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
		NowFunc:        func() time.Time { return time.Now().UTC() },
		Logger:         logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	if err := registerAuditCallbacks(db); err != nil {
		return nil, fmt.Errorf("registering audit callbacks: %w", err)
	}
	return db, nil
}

// Ping checks that the database answers; used by the health check.
func Ping(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Close releases the connection pool.
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// isNotFound reports whether err is GORM's "no rows" error.
func isNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

// isDuplicate reports whether err is a unique-index violation.
func isDuplicate(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey)
}
