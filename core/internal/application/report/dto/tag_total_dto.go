package dto

// TagTotalDTO is what was spent and received with a tag over the months asked. Amounts are
// the full amounts of the items carrying the tag (a person's share doesn't apply here) and
// refunds subtract from `expenses`. An item with several tags counts in each, so the totals
// don't add up to the projection.
type TagTotalDTO struct {
	TagID    string `json:"tagId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c20"`
	Name     string `json:"name" example:"Trip"`
	Color    string `json:"color,omitempty" example:"#1a2b3c"`
	IsPerson bool   `json:"isPerson" example:"false"`
	Expenses string `json:"expenses" example:"236.84"`
	Incomes  string `json:"incomes" example:"0.00"`
} //@name TagTotal
