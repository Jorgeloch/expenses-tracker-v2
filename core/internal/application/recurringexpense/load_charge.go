package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// loadCharge loads the user's account and card a recurring expense is charged to. An
// empty account ID means it isn't charged to a card bill.
func loadCharge(ctx context.Context, accounts repository.IBankAccountRepository, cards repository.ICardRepository,
	userID valueobject.ID, bankAccountID, cardID *string) (entity.RecurringExpenseCharge, error) {
	accountID, err := application.ParseOptionalResourceID(bankAccountID, "bank account")
	if err != nil {
		return entity.RecurringExpenseCharge{}, err
	}
	cardRef, err := application.ParseOptionalResourceID(cardID, "card")
	if err != nil {
		return entity.RecurringExpenseCharge{}, err
	}
	if accountID == nil {
		if cardRef != nil {
			return entity.RecurringExpenseCharge{}, domainerr.Validation("cardId needs the card's bankAccountId")
		}
		return entity.RecurringExpenseCharge{}, nil
	}

	account, err := accounts.FindByID(ctx, userID, *accountID)
	if err != nil {
		return entity.RecurringExpenseCharge{}, err
	}
	charge := entity.RecurringExpenseCharge{Account: &account}
	if cardRef != nil {
		card, err := cards.FindByID(ctx, userID, *cardRef)
		if err != nil {
			return entity.RecurringExpenseCharge{}, err
		}
		charge.Card = &card
	}
	return charge, nil
}
