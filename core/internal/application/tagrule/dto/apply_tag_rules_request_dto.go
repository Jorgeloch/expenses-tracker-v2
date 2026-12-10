package dto

// ApplyTagRulesRequestDTO limits which items ApplyTagRules looks at. Both bounds are
// optional and inclusive; leaving both out applies the rules to everything. Expenses are
// selected by date and series by having a segment active in the range.
type ApplyTagRulesRequestDTO struct {
	From *string `json:"from" example:"2026-01-01" format:"date"`
	To   *string `json:"to" example:"2026-12-31" format:"date"`
} //@name ApplyTagRulesRequest
