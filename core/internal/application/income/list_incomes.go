package income

import (
	"context"
	"sort"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ListIncomes lists every income occurrence in a date range: standalone incomes and the
// occurrences of recurring series, with overrides applied and skipped ones left out.
type ListIncomes struct {
	Incomes   repository.IIncomeRepository
	Overrides repository.IOccurrenceOverrideRepository
}

// Execute returns the occurrences ordered by date.
func (uc ListIncomes) Execute(ctx context.Context, in dto.ListIncomesRequestDTO) (appdto.PageDTO[dto.IncomeOccurrenceDTO], error) {
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return appdto.PageDTO[dto.IncomeOccurrenceDTO]{}, err
	}
	all, err := uc.occurrences(ctx, in)
	if err != nil {
		return appdto.PageDTO[dto.IncomeOccurrenceDTO]{}, err
	}
	return application.SlicePage(all, page), nil
}

// occurrences lists every occurrence of the range; it is bounded by application.MaxRangeYears.
func (uc ListIncomes) occurrences(ctx context.Context, in dto.ListIncomesRequestDTO) ([]dto.IncomeOccurrenceDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return nil, err
	}
	from, to, err := application.ParseDateRange(in.From, in.To)
	if err != nil {
		return nil, err
	}
	incomes, err := uc.Incomes.ListInRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}

	var recurringIDs []valueobject.ID
	for _, i := range incomes {
		if i.IsRecurring {
			recurringIDs = append(recurringIDs, i.ID)
		}
	}
	overrides, err := uc.Overrides.ListByParents(ctx, entity.OverrideOfIncome, recurringIDs)
	if err != nil {
		return nil, err
	}
	byParent := map[valueobject.ID][]entity.OccurrenceOverride{}
	for _, o := range overrides {
		byParent[o.ParentID] = append(byParent[o.ParentID], o)
	}

	out := []dto.IncomeOccurrenceDTO{}
	for _, i := range incomes {
		base := dto.IncomeOccurrenceDTO{
			IncomeID:    i.ID.String(),
			SeriesID:    i.SeriesID.String(),
			Description: i.Description,
			Recurring:   i.IsRecurring,
		}
		if !i.IsRecurring {
			base.Date, base.Amount = valueobject.FormatDate(i.Date), i.Amount.String()
			out = append(out, base)
			continue
		}
		for _, occ := range service.ExpandOccurrences(*i.Recurrence, i.Amount, byParent[i.ID], from, to) {
			o := base
			o.Date, o.Amount, o.Overridden = valueobject.FormatDate(occ.Date), occ.Amount.String(), occ.Overridden
			out = append(out, o)
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Date < out[b].Date })
	return out, nil
}
