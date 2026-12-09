package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IUserRepository persists users. Soft-deleted users are invisible to every method.
type IUserRepository interface {
	// Create stores a new user. Returns domainerr.ErrConflict if the email is already in use.
	Create(ctx context.Context, user entity.User) error
	// FindByID returns domainerr.ErrNotFound if there is no active user with that ID.
	FindByID(ctx context.Context, id valueobject.ID) (entity.User, error)
	// FindByEmail looks the user up by normalized email. Returns domainerr.ErrNotFound if absent.
	FindByEmail(ctx context.Context, email string) (entity.User, error)
	// Update saves the user's mutable fields. Returns domainerr.ErrConflict on a duplicate email.
	Update(ctx context.Context, user entity.User) error
	// SoftDelete marks the user as deleted, recording when and by whom.
	SoftDelete(ctx context.Context, id valueobject.ID) error
}
