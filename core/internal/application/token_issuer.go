package application

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// TokenIssuer creates access tokens for an authenticated user.
type TokenIssuer interface {
	Issue(userID valueobject.ID) (string, error)
}
