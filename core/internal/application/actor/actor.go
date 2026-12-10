// Package actor carries the authenticated user through a request's context.
//
// The HTTP auth middleware stores the user ID here; use cases read it to scope queries to
// that user, and the persistence audit callbacks read it to fill created_by, updated_by and
// deleted_by.
package actor

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type contextKey struct{}

// WithUser returns a copy of ctx that carries userID as the acting user.
func WithUser(ctx context.Context, userID valueobject.ID) context.Context {
	return context.WithValue(ctx, contextKey{}, userID)
}

// From returns the acting user's ID, and false when the context has none
// (e.g. system tasks or unauthenticated routes).
func From(ctx context.Context) (valueobject.ID, bool) {
	id, ok := ctx.Value(contextKey{}).(valueobject.ID)
	return id, ok && !id.IsZero()
}

// Require returns the acting user's ID, or domainerr.ErrUnauthorized when there is none.
// Use cases that act on the user's own data start with it.
func Require(ctx context.Context) (valueobject.ID, error) {
	id, ok := From(ctx)
	if !ok {
		return valueobject.ID{}, domainerr.ErrUnauthorized
	}
	return id, nil
}
