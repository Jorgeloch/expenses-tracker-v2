package card

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// DeleteCard soft-deletes a card. Expenses charged to it keep pointing to it, so their
// history is intact; its last digits can be registered again.
type DeleteCard struct {
	Cards repository.ICardRepository
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's card.
func (uc DeleteCard) Execute(ctx context.Context, id string) error {
	userID, err := actor.Require(ctx)
	if err != nil {
		return err
	}
	cardID, err := application.ParseResourceID(id, "card")
	if err != nil {
		return err
	}
	return uc.Cards.SoftDelete(ctx, userID, cardID)
}
