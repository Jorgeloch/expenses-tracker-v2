package service

import (
	"cmp"
	"slices"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ProjectionItemKind says what a projection item comes from.
type ProjectionItemKind string

const (
	StandaloneIncomeItem ProjectionItemKind = "INCOME"
	RecurringIncomeItem  ProjectionItemKind = "RECURRING_INCOME"
	CashExpenseItem      ProjectionItemKind = "CASH_EXPENSE"
	InstallmentItem      ProjectionItemKind = "INSTALLMENT"
	RecurringExpenseItem ProjectionItemKind = "RECURRING_EXPENSE"
)

// ProjectionItem is one amount that moves the balance in a month (its Competence).
type ProjectionItem struct {
	Kind       ProjectionItemKind
	Competence valueobject.YearMonth
	// Date is when it happened: the income or occurrence date, or the purchase date of an
	// installment.
	Date        time.Time
	Description string
	// Amount is signed as it affects the balance: incomes and refunds are positive,
	// expenses negative.
	Amount valueobject.Money
	// SourceID is the income, expense or recurring expense the item comes from.
	SourceID valueobject.ID
	// BankAccountID is set when the item is on that account's bill.
	BankAccountID *valueobject.ID
	CardID        *valueobject.ID
	// Installment is set on installments of purchases split in more than one.
	Installment *valueobject.InstallmentRef
	// Overridden is set on occurrences whose amount was changed by an override.
	Overridden bool
	Refund     bool
}

// IsIncome reports whether the item is an income (refunds are negative expenses, not
// incomes).
func (it ProjectionItem) IsIncome() bool {
	return it.Kind == StandaloneIncomeItem || it.Kind == RecurringIncomeItem
}

// ProjectionData is everything a user has recorded that the projection reads.
type ProjectionData struct {
	Accounts          []entity.BankAccount
	Expenses          []repository.ExpenseWithInstallments
	Incomes           []entity.Income
	RecurringExpenses []entity.RecurringExpense
	// Overrides of the incomes and recurring expenses above (other ones are ignored).
	Overrides []entity.OccurrenceOverride
}

// ProjectionItems turns the data into the items of every month up to `until` (included),
// ordered by competence, date and kind:
//
//   - incomes and cash expenses count in the month of their date;
//   - credit installments count on their bill (their competence);
//   - recurring occurrences (overrides applied, skipped ones left out) count in the month of
//     their date, or on the account's bill of that date when charged to an account.
func ProjectionItems(data ProjectionData, until valueobject.YearMonth) []ProjectionItem {
	lastDay := until.AddMonths(1).FirstDay().AddDate(0, 0, -1)
	accounts := make(map[valueobject.ID]entity.BankAccount, len(data.Accounts))
	for _, a := range data.Accounts {
		accounts[a.ID] = a
	}
	overrides := map[valueobject.ID][]entity.OccurrenceOverride{}
	for _, o := range data.Overrides {
		overrides[o.ParentID] = append(overrides[o.ParentID], o)
	}

	var items []ProjectionItem
	add := func(it ProjectionItem) {
		if !it.Competence.After(until) {
			items = append(items, it)
		}
	}

	for _, s := range data.Expenses {
		e := s.Expense
		if e.Method != valueobject.Credit {
			add(ProjectionItem{
				Kind: CashExpenseItem, Competence: valueobject.NewYearMonthFromDate(e.Date), Date: e.Date,
				Description: e.Description, Amount: e.SignedAmount().Neg(), SourceID: e.ID,
				Refund: e.Kind == valueobject.Refund,
			})
			continue
		}
		for _, in := range s.Installments {
			it := ProjectionItem{
				Kind: InstallmentItem, Competence: in.Competence, Date: e.Date, Description: e.Description,
				Amount: in.Amount.Neg(), SourceID: e.ID, BankAccountID: e.BankAccountID, CardID: e.CardID,
				Refund: e.Kind == valueobject.Refund,
			}
			if it.Refund {
				it.Amount = in.Amount
			}
			if in.Total > 1 {
				it.Installment = &valueobject.InstallmentRef{Number: in.Number, Total: in.Total}
			}
			add(it)
		}
	}

	for _, in := range data.Incomes {
		if !in.IsRecurring {
			add(ProjectionItem{
				Kind: StandaloneIncomeItem, Competence: valueobject.NewYearMonthFromDate(in.Date), Date: in.Date,
				Description: in.Description, Amount: in.Amount, SourceID: in.ID,
			})
			continue
		}
		for _, occ := range ExpandOccurrences(*in.Recurrence, in.Amount, overrides[in.ID], in.Recurrence.Start, lastDay) {
			add(ProjectionItem{
				Kind: RecurringIncomeItem, Competence: valueobject.NewYearMonthFromDate(occ.Date), Date: occ.Date,
				Description: in.Description, Amount: occ.Amount, SourceID: in.ID, Overridden: occ.Overridden,
			})
		}
	}

	for _, re := range data.RecurringExpenses {
		account, charged := entity.BankAccount{}, false
		if re.BankAccountID != nil {
			account, charged = accounts[*re.BankAccountID]
		}
		for _, occ := range ExpandOccurrences(re.Recurrence, re.Amount, overrides[re.ID], re.Recurrence.Start, lastDay) {
			it := ProjectionItem{
				Kind: RecurringExpenseItem, Competence: valueobject.NewYearMonthFromDate(occ.Date), Date: occ.Date,
				Description: re.Description, Amount: occ.Amount.Neg(), SourceID: re.ID, Overridden: occ.Overridden,
			}
			if charged {
				it.Competence = account.InvoiceCompetence(occ.Date)
				it.BankAccountID, it.CardID = re.BankAccountID, re.CardID
			}
			add(it)
		}
	}

	slices.SortStableFunc(items, func(a, b ProjectionItem) int {
		return cmp.Or(
			a.Competence.Compare(b.Competence),
			a.Date.Compare(b.Date),
			cmp.Compare(kindOrder(a.Kind), kindOrder(b.Kind)),
		)
	})
	return items
}

func kindOrder(k ProjectionItemKind) int {
	return slices.Index([]ProjectionItemKind{
		StandaloneIncomeItem, RecurringIncomeItem, CashExpenseItem, InstallmentItem, RecurringExpenseItem,
	}, k)
}

// FirstCompetence is the earliest month with an item; ok is false when there is none.
func FirstCompetence(items []ProjectionItem) (first valueobject.YearMonth, ok bool) {
	for _, it := range items {
		if !ok || it.Competence.Before(first) {
			first, ok = it.Competence, true
		}
	}
	return first, ok
}

// ItemsOf returns the items of one month, in order.
func ItemsOf(items []ProjectionItem, month valueobject.YearMonth) []ProjectionItem {
	var out []ProjectionItem
	for _, it := range items {
		if it.Competence == month {
			out = append(out, it)
		}
	}
	return out
}
