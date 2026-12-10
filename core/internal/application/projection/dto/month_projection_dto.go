package dto

// MonthProjectionDTO is one month of the projection. balance = previousBalance + income −
// expenses; expenses are net of refunds.
type MonthProjectionDTO struct {
	Competence      string                 `json:"competence" example:"2026-12"`
	Status          string                 `json:"status" enums:"PAST,CURRENT,FUTURE" example:"CURRENT"`
	PreviousBalance string                 `json:"previousBalance" example:"1200.00"`
	Income          string                 `json:"income" example:"6500.00"`
	Expenses        string                 `json:"expenses" example:"4321.90"`
	Balance         string                 `json:"balance" example:"3378.10"`
	Breakdown       ProjectionBreakdownDTO `json:"breakdown"`
} //@name MonthProjection
