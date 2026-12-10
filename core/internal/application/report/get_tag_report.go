package report

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/report/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GetTagReport returns a page of the user's tags, by name, each with its expense and income
// totals over a range of months. Only the page's tags are computed.
type GetTagReport struct {
	Tags        repository.ITagRepository
	Assignments repository.ITagAssignmentRepository
	History     history.Loader
	Clock       application.Clock
}

// Execute reads the months (default: the current one), refusing `to` before `from` and
// after the last month that can be projected (it isn't lowered, because a page has no room
// to say the range it used).
func (uc GetTagReport) Execute(ctx context.Context, in dto.GetTagReportRequestDTO) (appdto.PageDTO[dto.TagTotalDTO], error) {
	var none appdto.PageDTO[dto.TagTotalDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	current := valueobject.NewYearMonthFromDate(uc.Clock.Today())
	from, err := monthOr(in.From, current, "from")
	if err != nil {
		return none, err
	}
	to, err := monthOr(in.To, current, "to")
	if err != nil {
		return none, err
	}
	if to.Before(from) {
		return none, domainerr.Validation("to must not be before from")
	}
	if last := current.AddMonths(history.MaxMonthsAhead); to.After(last) {
		return none, domainerr.Validation("the report goes up to %s", last)
	}

	tags, err := uc.Tags.ListByUser(ctx, userID, repository.TagFilter{}, page.Repository())
	if err != nil {
		return none, err
	}
	ids := make([]valueobject.ID, len(tags.Items))
	for i, t := range tags.Items {
		ids[i] = t.ID
	}
	var totals map[valueobject.ID]service.TagTotal
	if len(ids) > 0 {
		data, err := uc.History.Load(ctx, userID, to)
		if err != nil {
			return none, err
		}
		assignments, err := uc.Assignments.ListByTags(ctx, userID, ids)
		if err != nil {
			return none, err
		}
		totals = service.TagTotals(data, assignments, from, to)
	}
	return application.MapPage(tags, page, func(t entity.Tag) dto.TagTotalDTO { return toTagTotalDTO(t, totals[t.ID]) }), nil
}

// monthOr parses an optional YYYY-MM query value.
func monthOr(s string, fallback valueobject.YearMonth, field string) (valueobject.YearMonth, error) {
	if s == "" {
		return fallback, nil
	}
	m, err := valueobject.ParseYearMonth(s)
	if err != nil {
		return valueobject.YearMonth{}, domainerr.Validation("%s must be a month (YYYY-MM)", field)
	}
	return m, nil
}
