package tagrule

import (
	"context"
	"errors"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	ruledto "github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ruleInput turns the conditions and actions of a request into domain values, checking
// that every account, card and tag they name belongs to the user. Naming something that
// isn't the user's is a validation error (422), not a 404: the thing is in the body.
type ruleInput struct {
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
	Tags     repository.ITagRepository
}

func (in ruleInput) conditions(ctx context.Context, userID valueobject.ID, c *ruledto.RuleConditionsDTO) (entity.RuleConditions, error) {
	var out entity.RuleConditions
	if c == nil {
		return out, nil
	}
	if c.BankAccountID != nil {
		id, err := bodyID(*c.BankAccountID, "bank account")
		if err != nil {
			return out, err
		}
		if _, err := in.Accounts.FindByID(ctx, userID, id); err != nil {
			return out, bodyReference(err, "bank account")
		}
		out.BankAccountID = &id
	}
	if c.CardID != nil {
		id, err := bodyID(*c.CardID, "card")
		if err != nil {
			return out, err
		}
		card, err := in.Cards.FindByID(ctx, userID, id)
		if err != nil {
			return out, bodyReference(err, "card")
		}
		switch {
		case out.BankAccountID == nil:
			// A card implies its account.
			account := card.BankAccountID
			out.BankAccountID = &account
		case *out.BankAccountID != card.BankAccountID:
			return out, domainerr.Validation("the card doesn't belong to the bank account")
		}
		out.CardID = &id
	}
	if c.Description != nil {
		d, err := valueobject.NewDescriptionCondition(c.Description.Op, c.Description.Value)
		if err != nil {
			return out, err
		}
		out.Description = &d
	}
	return out, nil
}

func (in ruleInput) actions(ctx context.Context, userID valueobject.ID, refs []dto.TagRefDTO) ([]entity.RuleAction, error) {
	out := make([]entity.RuleAction, len(refs))
	ids := make([]valueobject.ID, len(refs))
	for i, ref := range refs {
		id, err := tagging.ParseTagID(ref.TagID)
		if err != nil {
			return nil, err
		}
		share, err := tagging.ParseShare(ref.Share)
		if err != nil {
			return nil, err
		}
		out[i], ids[i] = entity.RuleAction{TagID: id, Share: share}, id
	}
	tags, err := in.Tags.FindByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[valueobject.ID]entity.Tag, len(tags))
	for _, t := range tags {
		byID[t.ID] = t
	}
	return out, service.ValidateRuleActions(out, byID)
}

func bodyID(s, resource string) (valueobject.ID, error) {
	id, err := valueobject.FromString(s)
	if err != nil {
		return valueobject.ID{}, domainerr.Validation("invalid %s id %q", resource, s)
	}
	return id, nil
}

// bodyReference turns "not found" for something named in a body into a validation error.
func bodyReference(err error, resource string) error {
	if errors.Is(err, domainerr.ErrNotFound) {
		return domainerr.Validation("the %s doesn't exist", resource)
	}
	return err
}
