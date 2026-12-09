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

// GetProjectionMonth returns one month of the projection with every item behind it.
type GetProjectionMonth struct {
	Accounts          repository.IBankAccountRepository
	Expenses          repository.IExpenseRepository
	Incomes           repository.IIncomeRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
	Clock             application.Clock
}

// Execute projects month (YYYY-MM). A month after the last one that can be projected is a
// validation error; a month before the first record has zero totals and no items.
func (uc GetProjectionMonth) Execute(ctx context.Context, month string) (dto.ProjectionMonthDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.ProjectionMonthDTO{}, err
	}
	m, err := valueobject.ParseYearMonth(month)
	if err != nil {
		return dto.ProjectionMonthDTO{}, domainerr.Validation("the month must be YYYY-MM")
	}
	today := uc.Clock.Today()
	if last := valueobject.NewYearMonthFromDate(today).AddMonths(MaxMonthsAhead); m.After(last) {
		return dto.ProjectionMonthDTO{}, domainerr.Validation("the projection goes up to %s", last)
	}

	l := loader{uc.Accounts, uc.Expenses, uc.Incomes, uc.RecurringExpenses, uc.Overrides}
	items, accounts, err := l.items(ctx, userID, m)
	if err != nil {
		return dto.ProjectionMonthDTO{}, err
	}
	summary := service.Project(items, accountIDs(accounts), m, m, today)[0]
	out := dto.ProjectionMonthDTO{
		Summary: toMonthProjectionDTO(summary, accountNames(accounts)),
		Items:   []dto.ProjectionItemDTO{},
	}
	for _, it := range service.ItemsOf(items, m) {
		out.Items = append(out.Items, toProjectionItemDTO(it))
	}
	return out, nil
}
