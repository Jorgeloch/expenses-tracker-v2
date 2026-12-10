package entity

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// MonthlySummary is one month of the projection: what came in, what went out and the
// balance carried over. It is computed from the stored records, never stored.
//
// Income and Expenses are totals (Expenses net of refunds, so it can be negative in a month
// of refunds only). Balance = PreviousBalance + Income − Expenses.
type MonthlySummary struct {
	Competence      valueobject.YearMonth
	Status          valueobject.MonthStatus
	PreviousBalance valueobject.Money
	Income          valueobject.Money
	Expenses        valueobject.Money
	Balance         valueobject.Money
	Breakdown       MonthlyBreakdown
}

// MonthlyBreakdown splits a month's totals by where the money came from or went.
type MonthlyBreakdown struct {
	// StandaloneIncome and RecurringIncome add up to Income.
	StandaloneIncome valueobject.Money
	RecurringIncome  valueobject.Money
	// Cash, Recurring and the bills add up to Expenses.
	// Cash is the cash expenses net of cash refunds.
	Cash valueobject.Money
	// Recurring is the recurring expenses not charged to a bank account.
	Recurring valueobject.Money
	// Bills are the totals of each bank account's bill due this month (installments and
	// card-charged recurring expenses, net of refunds), in the order the accounts were given.
	Bills []BillTotal
	// Refunds is the sum of the refunds of the month. It is informational: the refunds are
	// already subtracted from Cash and the bills.
	Refunds valueobject.Money
}

// BillTotal is what one bank account's bill adds to a month.
type BillTotal struct {
	BankAccountID valueobject.ID
	Total         valueobject.Money
}
