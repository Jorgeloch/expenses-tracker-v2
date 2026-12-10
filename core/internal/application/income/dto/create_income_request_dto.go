package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// CreateIncomeRequestDTO is the input of the CreateIncome use case: a standalone income
// (`recurring: false` with `date`) or a recurring one (`recurring: true` with
// `recurrence`).
type CreateIncomeRequestDTO struct {
	Description string                `json:"description" example:"Salary" maxLength:"200" validate:"required"`
	Amount      string                `json:"amount" example:"5000.00" validate:"required"`
	Recurring   bool                  `json:"recurring" example:"true"`
	Date        *string               `json:"date" format:"date" example:"2026-11-05"`
	Recurrence  *appdto.RecurrenceDTO `json:"recurrence"`
} //@name CreateIncomeRequest
