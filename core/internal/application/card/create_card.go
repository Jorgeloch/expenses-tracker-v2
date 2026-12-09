package card

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// CreateCard adds a card to one of the user's bank accounts.
type CreateCard struct {
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
}

// Execute returns domainerr.ErrConflict when the account already has a card with the same
// last digits.
func (uc CreateCard) Execute(ctx context.Context, in dto.CreateCardRequestDTO) (dto.CardDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.CardDTO{}, err
	}
	accountID, err := application.ParseResourceID(in.BankAccountID, "bank account")
	if err != nil {
		return dto.CardDTO{}, err
	}
	account, err := uc.Accounts.FindByID(ctx, userID, accountID)
	if err != nil {
		return dto.CardDTO{}, err
	}
	card, err := entity.NewCard(account, in.LastDigits, in.Nickname)
	if err != nil {
		return dto.CardDTO{}, err
	}
	if err := uc.Cards.Create(ctx, card); err != nil {
		return dto.CardDTO{}, err
	}
	return toCardDTO(card), nil
}
