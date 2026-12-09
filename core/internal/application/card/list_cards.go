package card

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListCards returns the cards of one of the user's bank accounts.
type ListCards struct {
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
}

// Execute returns domainerr.ErrNotFound when the account isn't the user's.
func (uc ListCards) Execute(ctx context.Context, in dto.ListCardsRequestDTO) (appdto.PageDTO[dto.CardDTO], error) {
	var none appdto.PageDTO[dto.CardDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	accountID, err := application.ParseResourceID(in.BankAccountID, "bank account")
	if err != nil {
		return none, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	if _, err := uc.Accounts.FindByID(ctx, userID, accountID); err != nil {
		return none, err
	}
	cards, err := uc.Cards.ListByBankAccount(ctx, userID, accountID, page.Repository())
	if err != nil {
		return none, err
	}
	return application.MapPage(cards, page, toCardDTO), nil
}
