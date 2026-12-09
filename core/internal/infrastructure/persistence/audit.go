package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"gorm.io/gorm"
)

// AuditModel holds the audit columns every table has. Embed it in every GORM model.
//
//   - CreatedAt/UpdatedAt are filled by GORM.
//   - CreatedBy/UpdatedBy are filled by the callbacks below from the acting user in the
//     context (actor.From). They stay NULL for system actions such as migrations and seeds.
//   - DeletedAt makes GORM soft-delete and hide deleted rows from every normal query.
//   - DeletedBy is set by SoftDelete, which every delete goes through.
type AuditModel struct {
	CreatedAt time.Time
	CreatedBy *uuid.UUID `gorm:"type:uuid"`
	UpdatedAt time.Time
	UpdatedBy *uuid.UUID `gorm:"type:uuid"`
	DeletedAt gorm.DeletedAt
	DeletedBy *uuid.UUID `gorm:"type:uuid"`
}

// registerAuditCallbacks hooks into every GORM create and update, so repositories can't
// forget to record who made the change.
func registerAuditCallbacks(db *gorm.DB) error {
	if err := db.Callback().Create().Before("gorm:create").
		Register("audit:created_by", setActorColumns("CreatedBy", "UpdatedBy")); err != nil {
		return err
	}
	return db.Callback().Update().Before("gorm:update").
		Register("audit:updated_by", setActorColumns("UpdatedBy"))
}

// setActorColumns returns a callback that sets the given fields to the acting user's ID.
//
// It does nothing when the model has no such field, when there is no actor in the context,
// or when hooks are skipped (UpdateColumns, used by SoftDelete, which sets deleted_by itself).
func setActorColumns(fields ...string) func(*gorm.DB) {
	return func(db *gorm.DB) {
		stmt := db.Statement
		if stmt.Schema == nil || stmt.SkipHooks {
			return
		}
		id, ok := actor.From(stmt.Context)
		if !ok {
			return
		}
		for _, name := range fields {
			if stmt.Schema.LookUpField(name) == nil {
				continue
			}
			value := id.Value
			stmt.SetColumn(name, &value, true)
		}
	}
}

// SoftDelete marks the rows of model matching query as deleted, recording when and by whom,
// in a single UPDATE … SET deleted_at = now(), deleted_by = :actor.
//
// Plain db.Delete can't set deleted_by, so every delete goes through here. Rows that are
// already deleted are left alone (GORM adds `deleted_at IS NULL`). It returns how many rows
// were deleted; callers turn 0 into domainerr.ErrNotFound when they expected one.
func SoftDelete(ctx context.Context, db *gorm.DB, model any, query any, args ...any) (int64, error) {
	return softDeleteSetting(ctx, db, model, nil, query, args...)
}

// softDeleteSetting is SoftDelete that also sets extra columns in the same UPDATE.
func softDeleteSetting(ctx context.Context, db *gorm.DB, model any, extra map[string]any, query any, args ...any) (int64, error) {
	columns := map[string]any{"deleted_at": time.Now().UTC()}
	for k, v := range extra {
		columns[k] = v
	}
	if id, ok := actor.From(ctx); ok {
		columns["deleted_by"] = id.Value
	}
	res := conn(ctx, db).Model(model).Where(query, args...).UpdateColumns(columns)
	return res.RowsAffected, res.Error
}
