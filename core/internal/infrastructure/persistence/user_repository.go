package persistence

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// userModel maps the users table.
type userModel struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name         string
	Email        string
	PasswordHash string
	AuditModel
}

func (userModel) TableName() string { return "users" }

func newUserModel(u entity.User) userModel {
	return userModel{
		ID:           u.ID.Value,
		Name:         u.Name,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
	}
}

func (m userModel) toEntity() entity.User {
	return entity.User{
		ID:           valueobject.IDFromUUID(m.ID),
		Name:         m.Name,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
	}
}

// UserRepository implements repository.IUserRepository.
type UserRepository struct {
	DB *gorm.DB
}

// Create implements repository.IUserRepository.
func (r UserRepository) Create(ctx context.Context, user entity.User) error {
	m := newUserModel(user)
	if err := conn(ctx, r.DB).Create(&m).Error; err != nil {
		return userError(err)
	}
	return nil
}

// FindByID implements repository.IUserRepository.
func (r UserRepository) FindByID(ctx context.Context, id valueobject.ID) (entity.User, error) {
	var m userModel
	if err := conn(ctx, r.DB).First(&m, "id = ?", id.Value).Error; err != nil {
		return entity.User{}, userError(err)
	}
	return m.toEntity(), nil
}

// FindByEmail implements repository.IUserRepository.
func (r UserRepository) FindByEmail(ctx context.Context, email string) (entity.User, error) {
	var m userModel
	if err := conn(ctx, r.DB).First(&m, "email = ?", email).Error; err != nil {
		return entity.User{}, userError(err)
	}
	return m.toEntity(), nil
}

// Update implements repository.IUserRepository.
func (r UserRepository) Update(ctx context.Context, user entity.User) error {
	m := newUserModel(user)
	res := conn(ctx, r.DB).Model(&userModel{}).Where("id = ?", m.ID).Updates(map[string]any{
		"name":          m.Name,
		"email":         m.Email,
		"password_hash": m.PasswordHash,
	})
	if res.Error != nil {
		return userError(res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("%w: user", domainerr.ErrNotFound)
	}
	return nil
}

// SoftDelete implements repository.IUserRepository.
func (r UserRepository) SoftDelete(ctx context.Context, id valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &userModel{}, "id = ?", id.Value)
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: user", domainerr.ErrNotFound)
	}
	return nil
}

// userError maps GORM errors to domain errors.
func userError(err error) error {
	switch {
	case isNotFound(err):
		return fmt.Errorf("%w: user", domainerr.ErrNotFound)
	case isDuplicate(err):
		return fmt.Errorf("%w: email already registered", domainerr.ErrConflict)
	default:
		return err
	}
}

// Models lists every GORM model, so tests can check each one against the migrated schema.
func Models() []any {
	return []any{&userModel{}}
}
