package entity

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// Installment is one monthly part of a credit expense, charged on the bill of Competence.
// Number goes from 1 to Total; the amounts of an expense's installments add up to its total.
type Installment struct {
	ID         valueobject.ID
	ExpenseID  valueobject.ID
	Number     int
	Total      int
	Amount     valueobject.Money
	Competence valueobject.YearMonth
}
