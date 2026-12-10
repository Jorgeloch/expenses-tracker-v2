package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// IncomeOccurrenceDTO is one dated income in a range: a standalone income, or one
// occurrence of a recurring series after its overrides.
type IncomeOccurrenceDTO struct {
	IncomeID    string `json:"incomeId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c04"`
	SeriesID    string `json:"seriesId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c04"`
	Description string `json:"description" example:"Salary"`
	Date        string `json:"date" format:"date" example:"2026-12-05"`
	Amount      string `json:"amount" example:"5000.00"`
	Recurring   bool   `json:"recurring" example:"true"`
	// Overridden is true when this occurrence's amount was changed on its own.
	Overridden bool `json:"overridden" example:"false"`
	// Tags are the series' tags; always present, possibly empty.
	Tags []appdto.ItemTagDTO `json:"tags"`
} //@name IncomeOccurrence
