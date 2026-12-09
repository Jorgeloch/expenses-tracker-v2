package tag

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// CreateTag creates a tag; its name must be new for the user, ignoring case.
type CreateTag struct {
	Tags repository.ITagRepository
}

// Execute returns domainerr.ErrConflict when the name is taken.
func (uc CreateTag) Execute(ctx context.Context, in dto.CreateTagRequestDTO) (dto.TagDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.TagDTO{}, err
	}
	tag, err := entity.NewTag(userID, in.Name, in.Color, in.IsPerson)
	if err != nil {
		return dto.TagDTO{}, err
	}
	if err := uc.Tags.Create(ctx, tag); err != nil {
		return dto.TagDTO{}, err
	}
	return toTagDTO(tag), nil
}
