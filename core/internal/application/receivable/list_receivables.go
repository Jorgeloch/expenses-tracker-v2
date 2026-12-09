package receivable

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ListReceivables returns a page of the user's person tags, by name, each with what the
// person owes (due, upcoming, repaid and the balance). Only the page's tags are summarized.
type ListReceivables struct {
	Tags        repository.ITagRepository
	Assignments repository.ITagAssignmentRepository
	History     history.Loader
	Clock       application.Clock
}

// Execute validates the page; every person tag is listed, with zeros when nothing is owed.
func (uc ListReceivables) Execute(ctx context.Context, in dto.ListReceivablesRequestDTO) (appdto.PageDTO[dto.ReceivableDTO], error) {
	var none appdto.PageDTO[dto.ReceivableDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	person := true
	tags, err := uc.Tags.ListByUser(ctx, userID, repository.TagFilter{IsPerson: &person}, page.Repository())
	if err != nil {
		return none, err
	}
	ids := make([]valueobject.ID, len(tags.Items))
	for i, t := range tags.Items {
		ids[i] = t.ID
	}
	lines, err := linesOf(ctx, uc.History, uc.Tags, uc.Assignments, uc.Clock, userID)
	if err != nil {
		return none, err
	}
	summaries := service.SummarizeReceivables(lines, ids)
	byTag := make(map[valueobject.ID]service.ReceivableSummary, len(summaries))
	for _, s := range summaries {
		byTag[s.TagID] = s
	}
	out := make([]dto.ReceivableDTO, len(tags.Items))
	for i, t := range tags.Items {
		out[i] = toReceivableDTO(t, byTag[t.ID])
	}
	return application.ToPageDTO(out, page, tags.Total), nil
}
