package tag

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListTags returns a page of the user's tags, ordered by name.
type ListTags struct {
	Tags repository.ITagRepository
}

// Execute validates the page and the person filter.
func (uc ListTags) Execute(ctx context.Context, in dto.ListTagsRequestDTO) (appdto.PageDTO[dto.TagDTO], error) {
	var none appdto.PageDTO[dto.TagDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	var filter repository.TagFilter
	switch in.Person {
	case "":
	case "true", "false":
		person := in.Person == "true"
		filter.IsPerson = &person
	default:
		return none, domainerr.Validation("invalid person %q: use true or false", in.Person)
	}
	tags, err := uc.Tags.ListByUser(ctx, userID, filter, page.Repository())
	if err != nil {
		return none, err
	}
	return application.MapPage(tags, page, toTagDTO), nil
}
