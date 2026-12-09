package tagrule

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// CreateTagRule creates a rule. It doesn't tag existing items: use ApplyTagRules for that.
type CreateTagRule struct {
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
	Tags     repository.ITagRepository
	Rules    repository.ITagRuleRepository
}

// Execute validates the rule against the user's accounts, cards and tags and stores it.
func (uc CreateTagRule) Execute(ctx context.Context, in dto.CreateTagRuleRequestDTO) (dto.TagRuleDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	input := ruleInput{Accounts: uc.Accounts, Cards: uc.Cards, Tags: uc.Tags}
	conditions, err := input.conditions(ctx, userID, in.Conditions)
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	actions, err := input.actions(ctx, userID, in.Actions)
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	details := entity.TagRuleDetails{
		Name: &in.Name, Priority: in.Priority, Enabled: in.Enabled, Conditions: &conditions, Actions: &actions,
	}
	if in.AppliesTo != "" {
		target, err := valueobject.ParseRuleTarget(in.AppliesTo)
		if err != nil {
			return dto.TagRuleDTO{}, err
		}
		details.AppliesTo = &target
	}
	rule, err := entity.NewTagRule(userID, details)
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	if err := uc.Rules.Create(ctx, rule); err != nil {
		return dto.TagRuleDTO{}, err
	}
	return toTagRuleDTO(rule), nil
}
