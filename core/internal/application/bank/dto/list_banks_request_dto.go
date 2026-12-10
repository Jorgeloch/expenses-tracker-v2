package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListBanksRequestDTO is the input of the ListBanks use case, read from the query string.
type ListBanksRequestDTO struct {
	appdto.PageRequestDTO
}
