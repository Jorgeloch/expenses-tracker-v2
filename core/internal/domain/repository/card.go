package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ICardRepository persists the cards of the users' bank accounts.
type ICardRepository interface {
	// Create returns domainerr.ErrConflict when the account already has a live card with
	// the same last digits. So does Update.
	Create(ctx context.Context, card entity.Card) error
	FindByID(ctx context.Context, userID, id valueobject.ID) (entity.Card, error)
	// ListByBankAccount returns a page of the account's cards ordered by last digits.
	ListByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID, page Page) (Paged[entity.Card], error)
	Update(ctx context.Context, card entity.Card) error
	SoftDelete(ctx context.Context, userID, id valueobject.ID) error
	// SoftDeleteByBankAccount deletes every card of the account (cascade on account delete).
	SoftDeleteByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) error
}
