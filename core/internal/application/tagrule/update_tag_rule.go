package tagrule

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// UpdateTagRule edits a rule. Tags the rule already gave stay as they are until the rules
// are applied again.
type UpdateTagRule struct {
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
	Tags     repository.ITagRepository
	Rules    repository.ITagRuleRepository
	Tx       application.TxManager
}

// Execute applies the non-nil fields; conditions and actions replace the whole value.
func (uc UpdateTagRule) Execute(ctx context.Context, in dto.UpdateTagRuleRequestDTO) (dto.TagRuleDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	ruleID, err := application.ParseResourceID(in.ID, "tag rule")
	if err != nil {
		return dto.TagRuleDTO{}, err
	}

	var updated entity.TagRule
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		rule, err := uc.Rules.FindByID(ctx, userID, ruleID)
		if err != nil {
			return err
		}
		details := entity.TagRuleDetails{Name: in.Name, Priority: in.Priority, Enabled: in.Enabled}
		input := ruleInput{Accounts: uc.Accounts, Cards: uc.Cards, Tags: uc.Tags}
		if in.AppliesTo != nil {
			// Not ParseRuleTarget: an explicit "" isn't a way to say ANY on update, the
			// domain refuses it.
			target := valueobject.RuleTarget(*in.AppliesTo)
			details.AppliesTo = &target
		}
		if in.Conditions != nil {
			conditions, err := input.conditions(ctx, userID, in.Conditions)
			if err != nil {
				return err
			}
			details.Conditions = &conditions
		}
		if in.Actions != nil {
			actions, err := input.actions(ctx, userID, *in.Actions)
			if err != nil {
				return err
			}
			details.Actions = &actions
		}
		if err := rule.Change(details); err != nil {
			return err
		}
		updated = rule
		return uc.Rules.Update(ctx, rule)
	})
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	return toTagRuleDTO(updated), nil
}
