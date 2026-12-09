package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// GetRecurringExpenseSeriesRequestDTO is the input of the GetRecurringExpenseSeries use
// case: any segment's ID from the path, the page from the query string.
type GetRecurringExpenseSeriesRequestDTO struct {
	ID string `form:"-"`
	appdto.PageRequestDTO
}
