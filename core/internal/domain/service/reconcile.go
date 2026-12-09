package service

import (
	"strings"
	"time"
	"unicode"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// BillRecords are the stored records an invoice is compared with.
type BillRecords struct {
	// Expenses may hold any of the user's expenses; only credit ones of the account count.
	Expenses []repository.ExpenseWithInstallments
	// Recurring may hold any recurring expense; only those charged to the account count.
	Recurring []entity.RecurringExpense
	// Overrides of the recurring expenses (skipped occurrences aren't expected).
	Overrides []entity.OccurrenceOverride
}

// RecurringMatchDays is how far from its scheduled date a recurring charge (a subscription)
// can be billed and still match.
const RecurringMatchDays = 3

// Reconcile compares the lines of an invoice of the account's bill `competence` with the
// stored credit expenses and recurring expenses of that account, and returns the preview
// rows.
//
//   - A line k/N matches a stored installment on that bill with the same number, total,
//     card and amount.
//   - Any other line matches a stored single-installment expense with the same card, date,
//     amount and kind.
//   - Matching counts: each stored entry matches one line at most, so two identical rides on
//     the same day need two stored expenses. Among equal candidates, one with the same
//     (normalized) description is preferred.
//   - A single purchase that matches no stored expense then matches an occurrence of a
//     recurring expense charged to the account: same amount, same card (any card when the
//     recurring expense has none), and dated at most RecurringMatchDays away. The closest
//     date wins, then the same description. Such rows can't be added again, so confirming
//     an invoice never counts a subscription twice.
//   - Lines charged to a card the account doesn't have are UNKNOWN_CARD; other unmatched
//     lines are MISSING.
//   - Installments and recurring occurrences on the bill that no line matched come last, as
//     EXTRA rows.
//
// Every line must be from the account's bank.
func Reconcile(account entity.BankAccount, cards []entity.Card, lines []valueobject.InvoiceLine, records BillRecords, competence valueobject.YearMonth) ([]entity.InvoiceRow, error) {
	if len(lines) == 0 {
		return nil, errNoTransactions
	}
	for _, l := range lines {
		if l.Bank != account.BankCode {
			return nil, domainerr.Validation("this invoice is from %s, but the bank account is at %s", l.Bank, account.BankCode)
		}
	}

	cardsByDigits := make(map[string]entity.Card, len(cards))
	digitsByCard := make(map[valueobject.ID]string, len(cards))
	for _, c := range cards {
		if c.BankAccountID == account.ID {
			cardsByDigits[c.LastDigits] = c
			digitsByCard[c.ID] = c.LastDigits
		}
	}
	entries := billEntries(account, records.Expenses, competence)
	occurrences := recurringEntries(account, records, competence)

	rows := make([]entity.InvoiceRow, 0, len(lines))
	for i, l := range lines {
		row := entity.InvoiceRow{Position: i, Line: l, Match: valueobject.Missing}
		if l.CardDigits != "" {
			card, ok := cardsByDigits[l.CardDigits]
			if !ok {
				row.Match = valueobject.UnknownCard
				rows = append(rows, row)
				continue
			}
			row.CardID = &card.ID
		}
		if e := pickEntry(entries, l, row.CardID); e != nil {
			e.used = true
			row.Match = valueobject.Matched
			row.MatchedExpenseID = &e.expense.ID
		} else if o := pickOccurrence(occurrences, l, row.CardID); o != nil {
			o.used = true
			row.Match = valueobject.Matched
			row.MatchedRecurringExpenseID = &o.expense.ID
		}
		rows = append(rows, row)
	}

	for _, e := range entries {
		if e.used || !e.onBill {
			continue
		}
		line := valueobject.InvoiceLine{
			Bank:        account.BankCode,
			Date:        e.expense.Date,
			Amount:      e.installment.Amount,
			Description: e.expense.Description,
			Kind:        e.expense.Kind,
		}
		if e.expense.CardID != nil {
			line.CardDigits = digitsByCard[*e.expense.CardID]
		}
		if e.installment.Total > 1 {
			line.Installment = &valueobject.InstallmentRef{Number: e.installment.Number, Total: e.installment.Total}
		}
		id := e.expense.ID
		rows = append(rows, entity.InvoiceRow{
			Position: len(rows), Line: line, Match: valueobject.Extra,
			CardID: e.expense.CardID, MatchedExpenseID: &id,
		})
	}
	for _, o := range occurrences {
		if o.used || !o.onBill {
			continue
		}
		line := valueobject.InvoiceLine{
			Bank: account.BankCode, Date: o.date, Amount: o.amount,
			Description: o.expense.Description, Kind: valueobject.Purchase,
		}
		if o.expense.CardID != nil {
			line.CardDigits = digitsByCard[*o.expense.CardID]
		}
		id := o.expense.ID
		rows = append(rows, entity.InvoiceRow{
			Position: len(rows), Line: line, Match: valueobject.Extra,
			CardID: o.expense.CardID, MatchedRecurringExpenseID: &id,
		})
	}
	return rows, nil
}

// recurringEntry is an occurrence of a recurring expense charged to the account.
type recurringEntry struct {
	expense entity.RecurringExpense
	date    time.Time
	amount  valueobject.Money
	// onBill is set when the occurrence is on the invoice's bill; occurrences of the
	// neighboring bills can match lines billed a few days off, but are never EXTRA.
	onBill bool
	used   bool
}

func recurringEntries(account entity.BankAccount, records BillRecords, competence valueobject.YearMonth) []*recurringEntry {
	overrides := map[valueobject.ID][]entity.OccurrenceOverride{}
	for _, o := range records.Overrides {
		overrides[o.ParentID] = append(overrides[o.ParentID], o)
	}
	// Bills cover about a month; two months on each side are enough for any closing day.
	from := competence.AddMonths(-2).FirstDay()
	to := competence.AddMonths(2).FirstDay()
	var entries []*recurringEntry
	for _, re := range records.Recurring {
		if re.BankAccountID == nil || *re.BankAccountID != account.ID {
			continue
		}
		for _, occ := range ExpandOccurrences(re.Recurrence, re.Amount, overrides[re.ID], from, to) {
			bill := account.InvoiceCompetence(occ.Date)
			if absMonths(bill, competence) > 1 {
				continue
			}
			entries = append(entries, &recurringEntry{
				expense: re, date: occ.Date, amount: occ.Amount, onBill: bill == competence,
			})
		}
	}
	return entries
}

func pickOccurrence(entries []*recurringEntry, l valueobject.InvoiceLine, cardID *valueobject.ID) *recurringEntry {
	if l.InInstallments() || l.Kind != valueobject.Purchase {
		return nil
	}
	want := normalizeDescription(l.Description)
	var best *recurringEntry
	bestDays, bestSame := 0, false
	for _, e := range entries {
		if e.used || e.amount != l.Amount {
			continue
		}
		if e.expense.CardID != nil && !sameCard(e.expense.CardID, cardID) {
			continue
		}
		days := absDays(e.date, l.Date)
		if days > RecurringMatchDays {
			continue
		}
		same := normalizeDescription(e.expense.Description) == want
		if best == nil || days < bestDays || (days == bestDays && same && !bestSame) {
			best, bestDays, bestSame = e, days, same
		}
	}
	return best
}

func absDays(a, b time.Time) int {
	d := int(valueobject.DateOf(a).Sub(valueobject.DateOf(b)).Hours() / 24)
	if d < 0 {
		return -d
	}
	return d
}

var errNoTransactions = domainerr.Validation("no transactions were found in the invoice")

// billEntry is a stored installment that an invoice line can match.
type billEntry struct {
	expense     entity.Expense
	installment entity.Installment
	// onBill is set when the installment is on the invoice's bill. Single purchases dated
	// within the invoice but stored on a neighboring bill (e.g. a closing day set one day
	// off) can still match, so they don't show up as missing; they are never EXTRA.
	onBill bool
	used   bool
}

func billEntries(account entity.BankAccount, stored []repository.ExpenseWithInstallments, competence valueobject.YearMonth) []*billEntry {
	var entries []*billEntry
	for _, s := range stored {
		e := s.Expense
		if e.Method != valueobject.Credit || e.BankAccountID == nil || *e.BankAccountID != account.ID {
			continue
		}
		for _, in := range s.Installments {
			onBill := in.Competence == competence
			if onBill || (in.Total == 1 && absMonths(in.Competence, competence) <= 1) {
				entries = append(entries, &billEntry{expense: e, installment: in, onBill: onBill})
			}
		}
	}
	return entries
}

func pickEntry(entries []*billEntry, l valueobject.InvoiceLine, cardID *valueobject.ID) *billEntry {
	var fallback *billEntry
	want := normalizeDescription(l.Description)
	for _, e := range entries {
		if e.used || !sameCard(e.expense.CardID, cardID) || e.installment.Amount != l.Amount {
			continue
		}
		if l.InInstallments() {
			if !e.onBill || e.installment.Number != l.Installment.Number || e.installment.Total != l.Installment.Total {
				continue
			}
		} else if e.installment.Total != 1 || !sameDay(e.expense.Date, l.Date) || e.expense.Kind != l.Kind {
			continue
		}
		if normalizeDescription(e.expense.Description) == want {
			return e
		}
		if fallback == nil {
			fallback = e
		}
	}
	return fallback
}

func sameCard(a, b *valueobject.ID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameDay(a, b time.Time) bool { return valueobject.DateOf(a).Equal(valueobject.DateOf(b)) }

func absMonths(a, b valueobject.YearMonth) int {
	d := (a.Year*12 + int(a.Month)) - (b.Year*12 + int(b.Month))
	if d < 0 {
		return -d
	}
	return d
}

var accentFolder = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "ê", "e", "è", "e", "ë", "e",
	"í", "i", "î", "i", "ì", "i", "ï", "i",
	"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ö", "o",
	"ú", "u", "û", "u", "ù", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

// normalizeDescription lowers the case, removes accents and keeps only letters and digits,
// so "DL *UberRides" and "dl*uberrides" are equal.
func normalizeDescription(s string) string {
	s = accentFolder.Replace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
