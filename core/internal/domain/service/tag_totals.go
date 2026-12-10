package service

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// TagTotal is what a tag was spent and received with over a range of months.
type TagTotal struct {
	TagID             valueobject.ID
	Expenses, Incomes valueobject.Money
}

// TagTotals adds, per tag, the full amounts of the projection items in [from, to] that
// carry it (refunds subtract from Expenses). Shares are ignored and tags overlap, so the
// totals don't add up to the projection. Tags without items are absent from the map.
func TagTotals(data ProjectionData, assignments []entity.TagAssignment, from, to valueobject.YearMonth) map[valueobject.ID]TagTotal {
	byItem := map[itemKey][]valueobject.ID{}
	for _, a := range assignments {
		k := itemKey{a.Kind, a.ItemID}
		byItem[k] = append(byItem[k], a.TagID)
	}
	recurringSeries := map[valueobject.ID]valueobject.ID{}
	for _, re := range data.RecurringExpenses {
		recurringSeries[re.ID] = re.SeriesID
	}
	incomeSeries := map[valueobject.ID]valueobject.ID{}
	for _, in := range data.Incomes {
		incomeSeries[in.ID] = in.SeriesID
	}

	totals := map[valueobject.ID]TagTotal{}
	for _, it := range ProjectionItems(data, to) {
		if it.Competence.Before(from) {
			continue
		}
		var tags []valueobject.ID
		switch it.Kind {
		case CashExpenseItem, InstallmentItem:
			tags = byItem[itemKey{valueobject.TaggedExpense, it.SourceID}]
		case RecurringExpenseItem:
			tags = byItem[itemKey{valueobject.TaggedRecurringExpense, recurringSeries[it.SourceID]}]
		default:
			tags = byItem[itemKey{valueobject.TaggedIncome, incomeSeries[it.SourceID]}]
		}
		for _, id := range tags {
			t := totals[id]
			t.TagID = id
			if it.IsIncome() {
				t.Incomes = t.Incomes.Add(it.Amount)
			} else {
				t.Expenses = t.Expenses.Add(it.Amount.Neg())
			}
			totals[id] = t
		}
	}
	return totals
}
