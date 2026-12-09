package recurringexpense

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func toRecurringExpenseDTO(e entity.RecurringExpense) dto.RecurringExpenseDTO {
	return dto.RecurringExpenseDTO{
		ID:            e.ID.String(),
		SeriesID:      e.SeriesID.String(),
		Description:   e.Description,
		Amount:        e.Amount.String(),
		Recurrence:    application.ToRecurrenceDTO(e.Recurrence),
		BankAccountID: application.FormatOptionalID(e.BankAccountID),
		CardID:        application.FormatOptionalID(e.CardID),
	}
}

func toRecurringExpenseDTOs(expenses []entity.RecurringExpense) []dto.RecurringExpenseDTO {
	out := make([]dto.RecurringExpenseDTO, len(expenses))
	for i, e := range expenses {
		out[i] = toRecurringExpenseDTO(e)
	}
	return out
}
