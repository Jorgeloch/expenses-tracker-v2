package card

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// DeleteCard soft-deletes a card and the tag rules that have a condition on it. Expenses charged to it keep pointing to it, so their
// history is intact; its last digits can be registered again.
type DeleteCard struct {
	Cards       repository.ICardRepository
	TagRules    repository.ITagRuleRepository
	Assignments repository.ITagAssignmentRepository
	Tx          application.TxManager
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
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.Cards.SoftDelete(ctx, userID, cardID); err != nil {
			return err
		}
		// The tag rules with a condition on the card go too; the tags they gave stay on
		// their items as manual tags.
		ruleIDs, err := uc.TagRules.DeleteByCard(ctx, userID, cardID)
		if err != nil {
			return err
		}
		_, err = uc.Assignments.DetachRules(ctx, userID, ruleIDs)
		return err
	})
}
