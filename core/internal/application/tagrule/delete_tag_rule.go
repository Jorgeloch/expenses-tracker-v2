package tagrule

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// DeleteTagRule soft-deletes a rule. The tags it gave stay on their items as manual tags
// (shares included), so applying the rules never strips them.
type DeleteTagRule struct {
	Rules       repository.ITagRuleRepository
	Assignments repository.ITagAssignmentRepository
	Tx          application.TxManager
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's rule.
func (uc DeleteTagRule) Execute(ctx context.Context, id string) error {
	userID, err := actor.Require(ctx)
	if err != nil {
		return err
	}
	ruleID, err := application.ParseResourceID(id, "tag rule")
	if err != nil {
		return err
	}
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.Rules.SoftDelete(ctx, userID, ruleID); err != nil {
			return err
		}
		_, err := uc.Assignments.DetachRules(ctx, userID, []valueobject.ID{ruleID})
		return err
	})
}
