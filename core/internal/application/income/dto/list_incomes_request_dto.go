package dto

// ListIncomesRequestDTO is the input of the ListIncomes use case, read from the query
// string. Both dates are required (YYYY-MM-DD, inclusive).
type ListIncomesRequestDTO struct {
	From string `form:"from"`
	To   string `form:"to"`
}
