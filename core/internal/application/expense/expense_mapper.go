package expense

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func toExpenseDTO(e entity.Expense, installments []entity.Installment, tags []appdto.ItemTagDTO) dto.ExpenseDTO {
	out := dto.ExpenseDTO{
		ID:             e.ID.String(),
		Description:    e.Description,
		Amount:         e.Amount.String(),
		Method:         string(e.Method),
		Kind:           string(e.Kind),
		Source:         string(e.Source),
		Date:           valueobject.FormatDate(e.Date),
		BankAccountID:  application.FormatOptionalID(e.BankAccountID),
		CardID:         application.FormatOptionalID(e.CardID),
		SourceImportID: application.FormatOptionalID(e.SourceImportID),
		Installments:   make([]dto.InstallmentDTO, len(installments)),
		Tags:           tags,
	}
	for i, in := range installments {
		out.Installments[i] = dto.InstallmentDTO{
			Number:     in.Number,
			Total:      in.Total,
			Amount:     in.Amount.String(),
			Competence: in.Competence.String(),
		}
	}
	return out
}
