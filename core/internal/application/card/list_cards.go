package card

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListCards returns the cards of one of the user's bank accounts.
type ListCards struct {
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
}

// Execute returns domainerr.ErrNotFound when the account isn't the user's.
func (uc ListCards) Execute(ctx context.Context, bankAccountID string) ([]dto.CardDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return nil, err
	}
	accountID, err := application.ParseResourceID(bankAccountID, "bank account")
	if err != nil {
		return nil, err
	}
	if _, err := uc.Accounts.FindByID(ctx, userID, accountID); err != nil {
		return nil, err
	}
	cards, err := uc.Cards.ListByBankAccount(ctx, userID, accountID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CardDTO, len(cards))
	for i, c := range cards {
		out[i] = toCardDTO(c)
	}
	return out, nil
}
