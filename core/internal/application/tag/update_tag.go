package tag

import (
	"context"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// UpdateTag changes a tag's name, color or person flag. A person tag can't become a normal
// one while an item assignment or a rule action gives it a share (409).
type UpdateTag struct {
	Tags        repository.ITagRepository
	Rules       repository.ITagRuleRepository
	Assignments repository.ITagAssignmentRepository
	Tx          application.TxManager
}

// Execute applies the non-nil fields and returns the updated tag.
func (uc UpdateTag) Execute(ctx context.Context, in dto.UpdateTagRequestDTO) (dto.TagDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.TagDTO{}, err
	}
	tagID, err := application.ParseResourceID(in.ID, "tag")
	if err != nil {
		return dto.TagDTO{}, err
	}

	var updated entity.Tag
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		tag, err := uc.Tags.FindByID(ctx, userID, tagID)
		if err != nil {
			return err
		}
		wasPerson := tag.IsPerson
		if err := tag.Change(entity.TagChanges{Name: in.Name, Color: in.Color, IsPerson: in.IsPerson}); err != nil {
			return err
		}
		if wasPerson && !tag.IsPerson {
			if err := uc.checkNoShares(ctx, userID, tagID); err != nil {
				return err
			}
		}
		updated = tag
		return uc.Tags.Update(ctx, tag)
	})
	if err != nil {
		return dto.TagDTO{}, err
	}
	return toTagDTO(updated), nil
}

func (uc UpdateTag) checkNoShares(ctx context.Context, userID, tagID valueobject.ID) error {
	shares, err := uc.Assignments.CountShares(ctx, userID, tagID)
	if err != nil {
		return err
	}
	if shares > 0 {
		noun := "items"
		if shares == 1 {
			noun = "item"
		}
		return fmt.Errorf("%w: the tag has a share on %d %s; remove the shares first", domainerr.ErrConflict, shares, noun)
	}
	rules, err := uc.Rules.ListByTag(ctx, userID, tagID)
	if err != nil {
		return err
	}
	for _, r := range rules {
		for _, a := range r.Actions {
			if a.TagID == tagID && a.Share != nil {
				return fmt.Errorf("%w: the rule %q gives the tag a share; remove the share first", domainerr.ErrConflict, r.Name)
			}
		}
	}
	return nil
}
