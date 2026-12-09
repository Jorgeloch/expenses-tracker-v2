// Package testsupport provides in-memory fakes of the ports and repositories, for unit and
// HTTP tests that don't need a database.
package testsupport

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// NoTx is a TxManager that just calls fn (the fakes aren't transactional).
type NoTx struct{}

// WithinTx implements application.TxManager.
func (NoTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// PlainHasher "hashes" by prefixing, so tests stay fast and deterministic.
type PlainHasher struct{}

// Hash implements application.PasswordHasher.
func (PlainHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }

// Matches implements application.PasswordHasher.
func (PlainHasher) Matches(hash, password string) bool { return hash == "hashed:"+password }

// StoredUser is a user as kept by InMemoryUsers, with the audit data a real database records.
type StoredUser struct {
	User      entity.User
	CreatedBy valueobject.ID
	Deleted   bool
	DeletedBy valueobject.ID
}

// InMemoryUsers implements repository.IUserRepository with a map, mimicking soft delete,
// the unique email index on live rows, and the audit columns.
type InMemoryUsers struct {
	mu    sync.Mutex
	Users map[valueobject.ID]*StoredUser
}

// NewInMemoryUsers returns an empty repository.
func NewInMemoryUsers() *InMemoryUsers {
	return &InMemoryUsers{Users: map[valueobject.ID]*StoredUser{}}
}

// Create implements repository.IUserRepository.
func (r *InMemoryUsers) Create(ctx context.Context, u entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.emailTaken(u.Email, u.ID) {
		return fmt.Errorf("%w: email already registered", domainerr.ErrConflict)
	}
	createdBy, _ := actor.From(ctx)
	r.Users[u.ID] = &StoredUser{User: u, CreatedBy: createdBy}
	return nil
}

// FindByID implements repository.IUserRepository.
func (r *InMemoryUsers) FindByID(_ context.Context, id valueobject.ID) (entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.Users[id]; ok && !s.Deleted {
		return s.User, nil
	}
	return entity.User{}, fmt.Errorf("%w: user", domainerr.ErrNotFound)
}

// FindByEmail implements repository.IUserRepository.
func (r *InMemoryUsers) FindByEmail(_ context.Context, email string) (entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.Users {
		if !s.Deleted && strings.EqualFold(s.User.Email, email) {
			return s.User, nil
		}
	}
	return entity.User{}, fmt.Errorf("%w: user", domainerr.ErrNotFound)
}

// Update implements repository.IUserRepository.
func (r *InMemoryUsers) Update(_ context.Context, u entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.Users[u.ID]
	if !ok || s.Deleted {
		return fmt.Errorf("%w: user", domainerr.ErrNotFound)
	}
	if r.emailTaken(u.Email, u.ID) {
		return fmt.Errorf("%w: email already registered", domainerr.ErrConflict)
	}
	s.User = u
	return nil
}

// SoftDelete implements repository.IUserRepository.
func (r *InMemoryUsers) SoftDelete(ctx context.Context, id valueobject.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.Users[id]
	if !ok || s.Deleted {
		return fmt.Errorf("%w: user", domainerr.ErrNotFound)
	}
	s.Deleted = true
	s.DeletedBy, _ = actor.From(ctx)
	return nil
}

func (r *InMemoryUsers) emailTaken(email string, except valueobject.ID) bool {
	for id, s := range r.Users {
		if id != except && !s.Deleted && strings.EqualFold(s.User.Email, email) {
			return true
		}
	}
	return false
}
