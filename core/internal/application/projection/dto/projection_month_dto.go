package dto

// ProjectionMonthDTO is one month of the projection with the items behind its numbers.
type ProjectionMonthDTO struct {
	Summary MonthProjectionDTO `json:"summary"`
	// Items are ordered by date; their amounts add up to income − expenses.
	Items []ProjectionItemDTO `json:"items"`
} //@name ProjectionMonth
