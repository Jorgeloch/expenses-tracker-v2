package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListInvoiceImportsRequestDTO is the input of the ListInvoiceImports use case, read from
// the query string.
type ListInvoiceImportsRequestDTO struct {
	appdto.PageRequestDTO
}
