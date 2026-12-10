package tagrule

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListTagRules returns a page of the user's rules, by priority and then age.
type ListTagRules struct {
	Rules repository.ITagRuleRepository
}

// Execute validates the page and lists the rules.
func (uc ListTagRules) Execute(ctx context.Context, in dto.ListTagRulesRequestDTO) (appdto.PageDTO[dto.TagRuleDTO], error) {
	var none appdto.PageDTO[dto.TagRuleDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	rules, err := uc.Rules.ListByUser(ctx, userID, page.Repository())
	if err != nil {
		return none, err
	}
	return application.MapPage(rules, page, toTagRuleDTO), nil
}
