package receivable

import (
	"context"
	"fmt"
	"slices"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ListReceivableLines returns the lines behind one person's receivable, newest first
// (month, then date), optionally filtered by month range and status.
type ListReceivableLines struct {
	Tags        repository.ITagRepository
	Assignments repository.ITagAssignmentRepository
	History     history.Loader
	Clock       application.Clock
}

// Execute returns domainerr.ErrNotFound for a malformed or unknown ID, another user's tag
// and a tag that isn't a person.
func (uc ListReceivableLines) Execute(ctx context.Context, in dto.ListReceivableLinesRequestDTO) (appdto.PageDTO[dto.ReceivableLineDTO], error) {
	var none appdto.PageDTO[dto.ReceivableLineDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	tagID, err := application.ParseResourceID(in.TagID, "tag")
	if err != nil {
		return none, err
	}
	tag, err := uc.Tags.FindByID(ctx, userID, tagID)
	if err != nil {
		return none, err
	}
	if !tag.IsPerson {
		return none, fmt.Errorf("%w: tag", domainerr.ErrNotFound)
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	from, to, err := parseMonths(in.From, in.To)
	if err != nil {
		return none, err
	}
	var status valueobject.ReceivableStatus
	if in.Status != "" {
		if status, err = valueobject.ParseReceivableStatus(in.Status); err != nil {
			return none, err
		}
	}

	lines, err := linesOf(ctx, uc.History, uc.Tags, uc.Assignments, uc.Clock, userID)
	if err != nil {
		return none, err
	}
	out := make([]dto.ReceivableLineDTO, 0, len(lines))
	for _, l := range slices.Backward(lines) { // newest first
		switch {
		case l.TagID != tagID,
			from != nil && l.Item.Competence.Before(*from),
			to != nil && l.Item.Competence.After(*to),
			status != "" && l.Status != status:
			continue
		}
		out = append(out, toReceivableLineDTO(l))
	}
	return application.SlicePage(out, page), nil
}

// parseMonths reads the optional from/to months of a query.
func parseMonths(from, to string) (f, t *valueobject.YearMonth, err error) {
	parse := func(s, field string) (*valueobject.YearMonth, error) {
		if s == "" {
			return nil, nil
		}
		m, err := valueobject.ParseYearMonth(s)
		if err != nil {
			return nil, domainerr.Validation("%s must be a month (YYYY-MM)", field)
		}
		return &m, nil
	}
	if f, err = parse(from, "from"); err != nil {
		return nil, nil, err
	}
	if t, err = parse(to, "to"); err != nil {
		return nil, nil, err
	}
	if f != nil && t != nil && t.Before(*f) {
		return nil, nil, domainerr.Validation("to must not be before from")
	}
	return f, t, nil
}
