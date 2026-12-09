package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// IncomeDTO is an income: standalone (`date`) or one segment of a recurring series
// (`recurrence`). Segments of the same series share `seriesId`.
type IncomeDTO struct {
	ID          string                `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c04"`
	SeriesID    string                `json:"seriesId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c04"`
	Description string                `json:"description" example:"Salary"`
	Amount      string                `json:"amount" example:"5000.00"`
	Recurring   bool                  `json:"recurring" example:"true"`
	Date        *string               `json:"date,omitempty" format:"date" example:"2026-11-05"`
	Recurrence  *appdto.RecurrenceDTO `json:"recurrence,omitempty"`
	// Tags are the series' tags (shared by every segment); always present, possibly empty.
	Tags []appdto.ItemTagDTO `json:"tags"`
} //@name Income
