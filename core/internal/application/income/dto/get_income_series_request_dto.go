package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// GetIncomeSeriesRequestDTO is the input of the GetIncomeSeries use case: any segment's
// ID from the path, the page from the query string.
type GetIncomeSeriesRequestDTO struct {
	ID string `form:"-"`
	appdto.PageRequestDTO
}
