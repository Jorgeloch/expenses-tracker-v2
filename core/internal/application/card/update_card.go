package card

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// UpdateCard changes a card's last digits or nickname.
type UpdateCard struct {
	Cards repository.ICardRepository
	Tx    application.TxManager
}

// Execute applies the non-nil fields and returns the updated card.
func (uc UpdateCard) Execute(ctx context.Context, in dto.UpdateCardRequestDTO) (dto.CardDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.CardDTO{}, err
	}
	cardID, err := application.ParseResourceID(in.ID, "card")
	if err != nil {
		return dto.CardDTO{}, err
	}

	var updated entity.Card
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		card, err := uc.Cards.FindByID(ctx, userID, cardID)
		if err != nil {
			return err
		}
		if err := card.Change(entity.CardChanges{LastDigits: in.LastDigits, Nickname: in.Nickname}); err != nil {
			return err
		}
		updated = card
		return uc.Cards.Update(ctx, card)
	})
	if err != nil {
		return dto.CardDTO{}, err
	}
	return toCardDTO(updated), nil
}
