package entity

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

type MonthlySummary struct {
	PreviousBalance valueobject.Money
	TotalIncome     valueobject.Money
	TotalExpenses   valueobject.Money
	TotalBalance    valueobject.Money
	Competence      valueobject.YearMonth
}

func NewMonthlySummary(
	previousBalance valueobject.Money,
	totalIncome valueobject.Money,
	totalExpenses valueobject.Money,
	totalBalance valueobject.Money,
	competence valueobject.YearMonth,
) MonthlySummary {
	return MonthlySummary{
		PreviousBalance: previousBalance,
		TotalIncome:     totalIncome,
		TotalExpenses:   totalExpenses,
		TotalBalance:    totalBalance,
		Competence:      competence,
	}
}
