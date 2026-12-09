package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListBankAccountsRequestDTO is the input of the ListBankAccounts use case, read from the
// query string.
type ListBankAccountsRequestDTO struct {
	appdto.PageRequestDTO
}
