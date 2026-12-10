package dto

// RecurrenceDTO is a repetition rule, shared by incomes and recurring expenses: every
// `interval` weeks, months or years from `start` (which sets the weekday or day of month)
// until `end` (inclusive, optional).
type RecurrenceDTO struct {
	Frequency string  `json:"frequency" enums:"WEEKLY,MONTHLY,YEARLY" example:"MONTHLY" validate:"required"`
	Interval  int     `json:"interval" example:"1" minimum:"1" maximum:"100" validate:"required"`
	Start     string  `json:"start" example:"2026-11-05" format:"date" validate:"required"`
	End       *string `json:"end,omitempty" example:"2027-12-31" format:"date"`
} //@name Recurrence
