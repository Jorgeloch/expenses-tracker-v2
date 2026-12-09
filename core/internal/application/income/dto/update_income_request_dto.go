package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// UpdateIncomeRequestDTO is the input of the UpdateIncome use case. Nil fields are kept.
//
// With From (YYYY-MM-DD), a recurring income is changed from that date on: the current
// segment ends the day before and a new segment of the same series starts. Without it the
// income is changed in place, which is only allowed for a standalone income or a series
// that hasn't started yet.
type UpdateIncomeRequestDTO struct {
	// ID comes from the path and From from the query string.
	ID          string                `json:"-"`
	From        string                `json:"-"`
	Description *string               `json:"description" example:"Salary" maxLength:"200"`
	Amount      *string               `json:"amount" example:"5500.00"`
	Date        *string               `json:"date" format:"date" example:"2026-11-06"`
	Recurrence  *appdto.RecurrenceDTO `json:"recurrence"`
} //@name UpdateIncomeRequest
