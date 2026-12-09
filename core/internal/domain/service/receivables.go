package service

import (
	"bytes"
	"cmp"
	"slices"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ReceivableInput is what ReceivableLines reads. Assignments are the live assignments of
// **all** the user's person tags (and only person tags): an income is split among every
// person tag on it, so leaving some out changes the others' repayments.
type ReceivableInput struct {
	Data        ProjectionData
	Assignments []entity.TagAssignment
	Today       time.Time
	// Horizon is the last month recurring occurrences and recurring incomes count in.
	Horizon valueobject.YearMonth
}

// ReceivableLine is one amount behind what a person owes or repaid.
type ReceivableLine struct {
	TagID valueobject.ID
	// Item is the projection item: the installment, occurrence, expense or income, with its
	// full amount and the sign it has in the projection.
	Item ProjectionItem
	// SeriesID is set on recurring lines (the segment is Item.SourceID).
	SeriesID *valueobject.ID
	Share    *valueobject.Share
	// Amount is the person's part: positive for what they owe and for repayments, negative
	// for refunds.
	Amount valueobject.Money
	Status valueobject.ReceivableStatus
}

type itemKey struct {
	kind valueobject.TaggedKind
	id   valueobject.ID
}

// ReceivableLines turns the projection items that carry a person tag into the lines of
// what each person owes (ADR 0022, 0023), in chronological order (competence, date, kind,
// source, tag).
//
//   - installments and cash expenses: the person's part of the whole purchase, split like
//     the installments (ShareParts); refunds count negatively;
//   - recurring expense occurrences: per occurrence after overrides, a percent rounded half
//     up, a fixed amount capped at the occurrence;
//   - incomes are repayments, split equally among the person tags on them;
//   - every installment counts, recurring occurrences and incomes only up to the Horizon.
//
// An owed line is DUE when its bill month (or, without a bill, its date) has come, else
// UPCOMING; a repayment is RECEIVED once its date has come, else EXPECTED.
func ReceivableLines(in ReceivableInput) []ReceivableLine {
	today := valueobject.DateOf(in.Today)
	currentMonth := valueobject.NewYearMonthFromDate(today)

	until := in.Horizon
	for _, s := range in.Data.Expenses {
		for _, inst := range s.Installments {
			if inst.Competence.After(until) {
				until = inst.Competence
			}
		}
	}

	byItem := map[itemKey][]entity.TagAssignment{}
	for _, a := range in.Assignments {
		k := itemKey{a.Kind, a.ItemID}
		byItem[k] = append(byItem[k], a)
	}
	for _, as := range byItem {
		slices.SortFunc(as, func(a, b entity.TagAssignment) int { return compareIDs(a.TagID, b.TagID) })
	}

	expenses := map[valueobject.ID]struct {
		total valueobject.Money
		n     int
	}{}
	for _, s := range in.Data.Expenses {
		expenses[s.Expense.ID] = struct {
			total valueobject.Money
			n     int
		}{s.Expense.Amount, max(len(s.Installments), 1)}
	}
	recurringSeries := map[valueobject.ID]valueobject.ID{}
	for _, re := range in.Data.RecurringExpenses {
		recurringSeries[re.ID] = re.SeriesID
	}
	incomeSeries := map[valueobject.ID]valueobject.ID{}
	for _, inc := range in.Data.Incomes {
		incomeSeries[inc.ID] = inc.SeriesID
	}

	var lines []ReceivableLine
	for _, it := range ProjectionItems(in.Data, until) {
		recurring := it.Kind == RecurringExpenseItem || it.Kind == RecurringIncomeItem
		if recurring && it.Competence.After(in.Horizon) {
			continue
		}
		if it.Kind == StandaloneIncomeItem && it.Competence.After(in.Horizon) {
			continue
		}

		switch it.Kind {
		case CashExpenseItem, InstallmentItem:
			exp := expenses[it.SourceID]
			k := 1
			if it.Installment != nil {
				k = it.Installment.Number
			}
			for _, a := range byItem[itemKey{valueobject.TaggedExpense, it.SourceID}] {
				parts, err := ShareParts(a.Share, exp.total, exp.n)
				if err != nil || k > len(parts) {
					continue
				}
				amount := parts[k-1]
				if it.Refund {
					amount = amount.Neg()
				}
				lines = append(lines, owedLine(a, it, nil, amount, today, currentMonth))
			}
		case RecurringExpenseItem:
			series := recurringSeries[it.SourceID]
			occurrence := it.Amount.Neg()
			for _, a := range byItem[itemKey{valueobject.TaggedRecurringExpense, series}] {
				amount := valueobject.ShareOf(a.Share, occurrence)
				if a.Share != nil && !a.Share.IsPercent() && amount.Cents > occurrence.Cents {
					amount = occurrence
				}
				lines = append(lines, owedLine(a, it, &series, amount, today, currentMonth))
			}
		default:
			series := incomeSeries[it.SourceID]
			as := byItem[itemKey{valueobject.TaggedIncome, series}]
			if len(as) == 0 {
				continue
			}
			parts, err := it.Amount.Split(len(as))
			if err != nil {
				continue
			}
			status := valueobject.ReceivableReceived
			if it.Date.After(today) {
				status = valueobject.ReceivableExpected
			}
			var seriesRef *valueobject.ID
			if it.Kind == RecurringIncomeItem {
				seriesRef = &series
			}
			for i, a := range as {
				lines = append(lines, ReceivableLine{TagID: a.TagID, Item: it, SeriesID: seriesRef, Amount: parts[i], Status: status})
			}
		}
	}

	slices.SortStableFunc(lines, func(a, b ReceivableLine) int {
		return cmp.Or(
			a.Item.Competence.Compare(b.Item.Competence),
			a.Item.Date.Compare(b.Item.Date),
			cmp.Compare(kindOrder(a.Item.Kind), kindOrder(b.Item.Kind)),
			compareIDs(a.Item.SourceID, b.Item.SourceID),
			compareIDs(a.TagID, b.TagID),
		)
	})
	return lines
}

func owedLine(a entity.TagAssignment, it ProjectionItem, series *valueobject.ID, amount valueobject.Money, today time.Time, current valueobject.YearMonth) ReceivableLine {
	due := !it.Date.After(today)
	if it.BankAccountID != nil {
		due = !it.Competence.After(current)
	}
	status := valueobject.ReceivableUpcoming
	if due {
		status = valueobject.ReceivableDue
	}
	return ReceivableLine{TagID: a.TagID, Item: it, SeriesID: series, Share: a.Share, Amount: amount, Status: status}
}

func compareIDs(a, b valueobject.ID) int { return bytes.Compare(a.Value[:], b.Value[:]) }

// ReceivableSummary is what a person owes: Due is what was already charged, Upcoming what
// is still to come, Repaid the money received, Balance = Due - Repaid (negative when they
// paid ahead). EXPECTED repayments are only lines.
type ReceivableSummary struct {
	TagID                          valueobject.ID
	Due, Upcoming, Repaid, Balance valueobject.Money
}

// SummarizeReceivables sums the lines of each given tag, in the order of tagIDs (zeros for
// a tag without lines).
func SummarizeReceivables(lines []ReceivableLine, tagIDs []valueobject.ID) []ReceivableSummary {
	out := make([]ReceivableSummary, len(tagIDs))
	index := make(map[valueobject.ID]int, len(tagIDs))
	for i, id := range tagIDs {
		out[i].TagID = id
		index[id] = i
	}
	for _, l := range lines {
		i, ok := index[l.TagID]
		if !ok {
			continue
		}
		switch l.Status {
		case valueobject.ReceivableDue:
			out[i].Due = out[i].Due.Add(l.Amount)
		case valueobject.ReceivableUpcoming:
			out[i].Upcoming = out[i].Upcoming.Add(l.Amount)
		case valueobject.ReceivableReceived:
			out[i].Repaid = out[i].Repaid.Add(l.Amount)
		}
	}
	for i := range out {
		out[i].Balance = out[i].Due.Sub(out[i].Repaid)
	}
	return out
}
