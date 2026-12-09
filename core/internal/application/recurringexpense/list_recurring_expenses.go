package recurringexpense

import (
	"context"
	"sort"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ListRecurringExpenses lists every recurring expense occurrence in a date range, with
// overrides applied and skipped ones left out.
type ListRecurringExpenses struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
}

// Execute returns the occurrences ordered by date.
func (uc ListRecurringExpenses) Execute(ctx context.Context, in dto.ListRecurringExpensesRequestDTO) (appdto.PageDTO[dto.RecurringExpenseOccurrenceDTO], error) {
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return appdto.PageDTO[dto.RecurringExpenseOccurrenceDTO]{}, err
	}
	all, err := uc.occurrences(ctx, in)
	if err != nil {
		return appdto.PageDTO[dto.RecurringExpenseOccurrenceDTO]{}, err
	}
	return application.SlicePage(all, page), nil
}

// occurrences lists every occurrence of the range; it is bounded by application.MaxRangeYears.
func (uc ListRecurringExpenses) occurrences(ctx context.Context, in dto.ListRecurringExpensesRequestDTO) ([]dto.RecurringExpenseOccurrenceDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return nil, err
	}
	from, to, err := application.ParseDateRange(in.From, in.To)
	if err != nil {
		return nil, err
	}
	expenses, err := uc.RecurringExpenses.ListInRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}

	ids := make([]valueobject.ID, len(expenses))
	for i, e := range expenses {
		ids[i] = e.ID
	}
	overrides, err := uc.Overrides.ListByParents(ctx, entity.OverrideOfRecurringExpense, ids)
	if err != nil {
		return nil, err
	}
	byParent := map[valueobject.ID][]entity.OccurrenceOverride{}
	for _, o := range overrides {
		byParent[o.ParentID] = append(byParent[o.ParentID], o)
	}

	out := []dto.RecurringExpenseOccurrenceDTO{}
	for _, e := range expenses {
		for _, occ := range service.ExpandOccurrences(e.Recurrence, e.Amount, byParent[e.ID], from, to) {
			out = append(out, dto.RecurringExpenseOccurrenceDTO{
				RecurringExpenseID: e.ID.String(),
				SeriesID:           e.SeriesID.String(),
				Description:        e.Description,
				Date:               valueobject.FormatDate(occ.Date),
				Amount:             occ.Amount.String(),
				BankAccountID:      application.FormatOptionalID(e.BankAccountID),
				CardID:             application.FormatOptionalID(e.CardID),
				Overridden:         occ.Overridden,
			})
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Date < out[b].Date })
	return out, nil
}
