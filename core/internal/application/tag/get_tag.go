package tag

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetTag returns one of the user's tags.
type GetTag struct {
	Tags repository.ITagRepository
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's tag.
func (uc GetTag) Execute(ctx context.Context, id string) (dto.TagDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.TagDTO{}, err
	}
	tagID, err := application.ParseResourceID(id, "tag")
	if err != nil {
		return dto.TagDTO{}, err
	}
	tag, err := uc.Tags.FindByID(ctx, userID, tagID)
	if err != nil {
		return dto.TagDTO{}, err
	}
	return toTagDTO(tag), nil
}
