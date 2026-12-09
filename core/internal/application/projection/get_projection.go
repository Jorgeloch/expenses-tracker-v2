package projection

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

const (
	// DefaultPageMonths is how many months a projection page has by default.
	DefaultPageMonths = 12
	// MaxPageMonths caps the months of one projection page.
	MaxPageMonths = 24
)

// GetProjection returns one page of the monthly projection. The front shows the current
// month first (the default), then asks for the coming months (up to MaxMonthsAhead) and
// pages back through the history for charts.
type GetProjection struct {
	Accounts          repository.IBankAccountRepository
	Expenses          repository.IExpenseRepository
	Incomes           repository.IIncomeRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
	Clock             application.Clock
}

// Execute adjusts the range to the bounds: `from` is raised to the first record and `to` is
// lowered to the last month that can be projected. A range that ends before the first
// record has no months.
func (uc GetProjection) Execute(ctx context.Context, in dto.GetProjectionRequestDTO) (dto.ProjectionDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.ProjectionDTO{}, err
	}
	today := uc.Clock.Today()
	current := valueobject.NewYearMonthFromDate(today)
	from, err := monthOr(in.From, current, "from")
	if err != nil {
		return dto.ProjectionDTO{}, err
	}
	to, err := monthOr(in.To, current, "to")
	if err != nil {
		return dto.ProjectionDTO{}, err
	}
	if to.Before(from) {
		return dto.ProjectionDTO{}, domainerr.Validation("to must not be before from")
	}
	limit := DefaultPageMonths
	if in.Limit != nil {
		limit = *in.Limit
	}
	if limit < 1 || limit > MaxPageMonths {
		return dto.ProjectionDTO{}, domainerr.Validation("limit must be between 1 and %d", MaxPageMonths)
	}

	last := current.AddMonths(MaxMonthsAhead)
	if from.After(last) {
		return dto.ProjectionDTO{}, domainerr.Validation("the projection goes up to %s", last)
	}
	if to.After(last) {
		to = last
	}
	l := loader{uc.Accounts, uc.Expenses, uc.Incomes, uc.RecurringExpenses, uc.Overrides}
	items, accounts, err := l.items(ctx, userID, to)
	if err != nil {
		return dto.ProjectionDTO{}, err
	}
	first, last := bounds(items, current)
	if from.Before(first) {
		from = first
	}

	out := dto.ProjectionDTO{
		Months: []dto.MonthProjectionDTO{},
		Bounds: dto.ProjectionBoundsDTO{First: first.String(), Last: last.String()},
		Page:   dto.ProjectionPageDTO{From: from.String(), To: to.String()},
	}
	if to.Before(from) {
		return out, nil
	}
	pageTo := from.AddMonths(limit - 1)
	if pageTo.Before(to) {
		next := pageTo.AddMonths(1).String()
		out.Page.Next = &next
	} else {
		pageTo = to
	}
	out.Page.To = pageTo.String()
	names := accountNames(accounts)
	for _, s := range service.Project(items, accountIDs(accounts), from, pageTo, today) {
		out.Months = append(out.Months, toMonthProjectionDTO(s, names))
	}
	return out, nil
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
