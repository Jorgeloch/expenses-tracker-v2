package recurringexpense

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func toRecurringExpenseDTO(e entity.RecurringExpense, tags []appdto.ItemTagDTO) dto.RecurringExpenseDTO {
	return dto.RecurringExpenseDTO{
		ID:            e.ID.String(),
		SeriesID:      e.SeriesID.String(),
		Description:   e.Description,
		Amount:        e.Amount.String(),
		Recurrence:    application.ToRecurrenceDTO(e.Recurrence),
		BankAccountID: application.FormatOptionalID(e.BankAccountID),
		CardID:        application.FormatOptionalID(e.CardID),
		Tags:          tags,
	}
}

func toRecurringExpenseDTOs(expenses []entity.RecurringExpense, tags map[valueobject.ID][]appdto.ItemTagDTO) []dto.RecurringExpenseDTO {
	out := make([]dto.RecurringExpenseDTO, len(expenses))
	for i, e := range expenses {
		out[i] = toRecurringExpenseDTO(e, tags[e.SeriesID])
	}
	return out
}
