package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListReceivableLinesRequestDTO is the input of the ListReceivableLines use case: the tag ID
// comes from the path, the rest from the query string.
type ListReceivableLinesRequestDTO struct {
	TagID string `form:"-"`
	// From and To are months (YYYY-MM) that keep the lines of those months (bill month for
	// items on a bill, month of the date otherwise).
	From string `form:"from"`
	To   string `form:"to"`
	// Status keeps one status: DUE, UPCOMING, RECEIVED or EXPECTED.
	Status string `form:"status"`
	appdto.PageRequestDTO
}
