package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListExpensesRequestDTO is the input of the ListExpenses use case, read from the query
// string. Empty fields don't filter.
type ListExpensesRequestDTO struct {
	// From and To bound the purchase date (YYYY-MM-DD), both included.
	From          string `form:"from"`
	To            string `form:"to"`
	BankAccountID string `form:"bankAccountId"`
	appdto.PageRequestDTO
}
