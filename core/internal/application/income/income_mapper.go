package income

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func toIncomeDTO(i entity.Income) dto.IncomeDTO {
	out := dto.IncomeDTO{
		ID:          i.ID.String(),
		SeriesID:    i.SeriesID.String(),
		Description: i.Description,
		Amount:      i.Amount.String(),
		Recurring:   i.IsRecurring,
	}
	if i.IsRecurring {
		rule := application.ToRecurrenceDTO(*i.Recurrence)
		out.Recurrence = &rule
	} else {
		date := valueobject.FormatDate(i.Date)
		out.Date = &date
	}
	return out
}

func toIncomeDTOs(incomes []entity.Income) []dto.IncomeDTO {
	out := make([]dto.IncomeDTO, len(incomes))
	for i, in := range incomes {
		out[i] = toIncomeDTO(in)
	}
	return out
}
