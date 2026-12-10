package tagrule

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetTagRule returns one of the user's rules.
type GetTagRule struct {
	Rules repository.ITagRuleRepository
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's rule.
func (uc GetTagRule) Execute(ctx context.Context, id string) (dto.TagRuleDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	ruleID, err := application.ParseResourceID(id, "tag rule")
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	rule, err := uc.Rules.FindByID(ctx, userID, ruleID)
	if err != nil {
		return dto.TagRuleDTO{}, err
	}
	return toTagRuleDTO(rule), nil
}
