package dto

// ListRecurringExpensesRequestDTO is the input of the ListRecurringExpenses use case, read
// from the query string. Both dates are required (YYYY-MM-DD, inclusive).
type ListRecurringExpensesRequestDTO struct {
	From string `form:"from"`
	To   string `form:"to"`
}
