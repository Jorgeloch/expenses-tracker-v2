package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ITagRuleRepository persists tag rules together with their actions.
type ITagRuleRepository interface {
	Create(ctx context.Context, rule entity.TagRule) error
	FindByID(ctx context.Context, userID, id valueobject.ID) (entity.TagRule, error)
	// ListByUser returns a page of the user's rules, by priority and then age.
	ListByUser(ctx context.Context, userID valueobject.ID, page Page) (Paged[entity.TagRule], error)
	// ListEnabled returns every enabled rule of the user.
	ListEnabled(ctx context.Context, userID valueobject.ID) ([]entity.TagRule, error)
	// ListByTag returns the rules with an action giving the tag.
	ListByTag(ctx context.Context, userID, tagID valueobject.ID) ([]entity.TagRule, error)
	// Update saves the rule's fields and replaces its actions.
	Update(ctx context.Context, rule entity.TagRule) error
	// SoftDelete deletes the rule and its actions.
	SoftDelete(ctx context.Context, userID, id valueobject.ID) error
	// DeleteByBankAccount deletes the rules with a condition on the account (or its cards)
	// and returns their IDs, so the caller can detach their tags (DetachRules).
	DeleteByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) ([]valueobject.ID, error)
	// DeleteByCard deletes the rules with a condition on the card and returns their IDs.
	DeleteByCard(ctx context.Context, userID, cardID valueobject.ID) ([]valueobject.ID, error)
}
