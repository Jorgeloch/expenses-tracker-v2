package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListRecurringExpensesRequestDTO is the input of the ListRecurringExpenses use case, read
// from the query string. Both dates are required (YYYY-MM-DD, inclusive); `tags` and
// `tagMatch` keep the series that have the tags.
type ListRecurringExpensesRequestDTO struct {
	From string `form:"from"`
	To   string `form:"to"`
	appdto.TagFilterRequestDTO
	appdto.PageRequestDTO
}
