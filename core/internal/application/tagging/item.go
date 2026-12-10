package tagging

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Item is a taggable item as validation and the rules see it.
type Item struct {
	// ID is the expense's ID, or the series ID of an income or recurring expense.
	ID valueobject.ID
	// Amount is what person shares are measured against (the latest segment's for a
	// series); unused for incomes.
	Amount  valueobject.Money
	Subject entity.RuleSubject
}

// Kind is the item's kind.
func (i Item) Kind() valueobject.TaggedKind { return i.Subject.Kind }

// ExpenseItem describes an expense.
func ExpenseItem(e entity.Expense) Item {
	return Item{ID: e.ID, Amount: e.Amount, Subject: entity.RuleSubject{
		Kind: valueobject.TaggedExpense, BankAccountID: e.BankAccountID, CardID: e.CardID, Description: e.Description,
	}}
}

// IncomeItem describes the series of an income segment, which must be the series' latest
// one: its amount is what shares are measured against.
func IncomeItem(i entity.Income) Item {
	return Item{ID: i.SeriesID, Amount: i.Amount, Subject: entity.RuleSubject{
		Kind: valueobject.TaggedIncome, Description: i.Description,
	}}
}

// RecurringExpenseItem describes the series of a recurring expense segment, which must
// be the series' latest one.
func RecurringExpenseItem(r entity.RecurringExpense) Item {
	return Item{ID: r.SeriesID, Amount: r.Amount, Subject: entity.RuleSubject{
		Kind: valueobject.TaggedRecurringExpense, BankAccountID: r.BankAccountID, CardID: r.CardID, Description: r.Description,
	}}
}

// IDs returns the IDs of the items.
func IDs(items []Item) []valueobject.ID {
	out := make([]valueobject.ID, len(items))
	for i, it := range items {
		out[i] = it.ID
	}
	return out
}
