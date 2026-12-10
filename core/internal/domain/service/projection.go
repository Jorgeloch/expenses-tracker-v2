package service

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Project sums the items into one summary per month from `from` to `to` (both included).
// The first month's PreviousBalance is the net of every item before it, so the balance is 0
// before the first record and a page of months doesn't depend on the previous page. Bills
// follow the order of accountOrder; accounts not in it come after, in order of appearance.
func Project(items []ProjectionItem, accountOrder []valueobject.ID, from, to valueobject.YearMonth, today time.Time) []entity.MonthlySummary {
	if to.Before(from) {
		return nil
	}
	months := valueobject.YearMonthRange(from, to)
	index := make(map[valueobject.YearMonth]int, len(months))
	out := make([]entity.MonthlySummary, len(months))
	bills := make([]map[valueobject.ID]valueobject.Money, len(months))
	for i, m := range months {
		index[m] = i
		out[i] = entity.MonthlySummary{Competence: m, Status: valueobject.MonthStatusOf(m, today)}
		bills[i] = map[valueobject.ID]valueobject.Money{}
	}

	var before valueobject.Money
	billOrder := append([]valueobject.ID(nil), accountOrder...)
	for _, it := range items {
		if it.Competence.Before(from) {
			before = before.Add(it.Amount)
			continue
		}
		i, ok := index[it.Competence]
		if !ok {
			continue
		}
		s := &out[i]
		if it.IsIncome() {
			s.Income = s.Income.Add(it.Amount)
			if it.Kind == StandaloneIncomeItem {
				s.Breakdown.StandaloneIncome = s.Breakdown.StandaloneIncome.Add(it.Amount)
			} else {
				s.Breakdown.RecurringIncome = s.Breakdown.RecurringIncome.Add(it.Amount)
			}
			continue
		}
		spent := it.Amount.Neg()
		s.Expenses = s.Expenses.Add(spent)
		if it.Refund {
			s.Breakdown.Refunds = s.Breakdown.Refunds.Add(it.Amount)
		}
		switch {
		case it.BankAccountID != nil:
			id := *it.BankAccountID
			if !containsID(billOrder, id) {
				billOrder = append(billOrder, id)
			}
			bills[i][id] = bills[i][id].Add(spent)
		case it.Kind == CashExpenseItem:
			s.Breakdown.Cash = s.Breakdown.Cash.Add(spent)
		default:
			s.Breakdown.Recurring = s.Breakdown.Recurring.Add(spent)
		}
	}

	balance := before
	for i := range out {
		s := &out[i]
		s.PreviousBalance = balance
		s.Balance = balance.Add(s.Income).Sub(s.Expenses)
		balance = s.Balance
		for _, id := range billOrder {
			if total, ok := bills[i][id]; ok {
				s.Breakdown.Bills = append(s.Breakdown.Bills, entity.BillTotal{BankAccountID: id, Total: total})
			}
		}
	}
	return out
}

func containsID(ids []valueobject.ID, id valueobject.ID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
