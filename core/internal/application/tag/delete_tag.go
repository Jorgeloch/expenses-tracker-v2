package tag

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// DeleteTag soft-deletes a tag and removes it everywhere: from every item and from every
// rule that gave it. A rule left with no tags is disabled.
type DeleteTag struct {
	Tags        repository.ITagRepository
	Rules       repository.ITagRuleRepository
	Assignments repository.ITagAssignmentRepository
	Tx          application.TxManager
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's tag.
func (uc DeleteTag) Execute(ctx context.Context, id string) error {
	userID, err := actor.Require(ctx)
	if err != nil {
		return err
	}
	tagID, err := application.ParseResourceID(id, "tag")
	if err != nil {
		return err
	}
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := uc.Tags.FindByID(ctx, userID, tagID); err != nil {
			return err
		}
		if err := uc.Assignments.DeleteByTag(ctx, userID, tagID); err != nil {
			return err
		}
		rules, err := uc.Rules.ListByTag(ctx, userID, tagID)
		if err != nil {
			return err
		}
		for _, rule := range rules {
			rule.RemoveTag(tagID)
			if err := uc.Rules.Update(ctx, rule); err != nil {
				return err
			}
		}
		return uc.Tags.SoftDelete(ctx, userID, tagID)
	})
}
