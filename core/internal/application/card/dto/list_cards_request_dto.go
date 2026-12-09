package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListCardsRequestDTO is the input of the ListCards use case: the account from the path,
// the page from the query string.
type ListCardsRequestDTO struct {
	BankAccountID string `form:"-"`
	appdto.PageRequestDTO
}
