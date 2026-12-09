package service_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// receivableFixture: an account closing on the 8th and due on the 15th, today 2026-12-09
// (horizon 2027-11) and one person tag.
type receivableFixture struct {
	t       *testing.T
	pf      projectionFixture
	user    valueobject.ID
	tag     valueobject.ID
	data    service.ProjectionData
	assigns []entity.TagAssignment
}

var today = date(2026, time.December, 9)

func newReceivableFixture(t *testing.T) *receivableFixture {
	t.Helper()
	acc := newAccount(t, 8, 15)
	f := &receivableFixture{t: t, pf: projectionFixture{account: acc}, user: acc.UserID, tag: newID(t)}
	f.data.Accounts = []entity.BankAccount{acc}
	return f
}

func newID(t *testing.T) valueobject.ID {
	t.Helper()
	id, err := valueobject.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *receivableFixture) assign(kind valueobject.TaggedKind, item, tag valueobject.ID, share *valueobject.Share) {
	f.t.Helper()
	a, err := entity.NewTagAssignment(f.user, kind, item, tag, valueobject.TagManual, nil, share)
	if err != nil {
		f.t.Fatal(err)
	}
	f.assigns = append(f.assigns, a)
}

func (f *receivableFixture) credit(c int64, d time.Time, kind valueobject.ExpenseKind, n int) repository.ExpenseWithInstallments {
	f.t.Helper()
	e := f.pf.credit(f.t, "Phone", c, d, kind, n)
	f.data.Expenses = append(f.data.Expenses, e)
	return e
}

func (f *receivableFixture) cash(c int64, d time.Time, kind valueobject.ExpenseKind) entity.Expense {
	f.t.Helper()
	e, err := entity.NewCashExpense(f.user, entity.ExpenseDetails{Description: "Dinner", Amount: cents(c), Kind: kind, Date: d})
	if err != nil {
		f.t.Fatal(err)
	}
	f.data.Expenses = append(f.data.Expenses, repository.ExpenseWithInstallments{Expense: e})
	return e
}

func (f *receivableFixture) monthly(start time.Time) valueobject.Recurrence {
	f.t.Helper()
	r, err := valueobject.NewRecurrence(valueobject.Monthly, 1, start, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	return r
}

func (f *receivableFixture) recurring(c int64, start time.Time, onAccount bool) entity.RecurringExpense {
	f.t.Helper()
	charge := entity.RecurringExpenseCharge{}
	if onAccount {
		charge.Account = &f.pf.account
	}
	re, err := entity.NewRecurringExpense(f.user, "Streaming", cents(c), f.monthly(start), charge)
	if err != nil {
		f.t.Fatal(err)
	}
	f.data.RecurringExpenses = append(f.data.RecurringExpenses, re)
	return re
}

func (f *receivableFixture) income(c int64, d time.Time) entity.Income {
	f.t.Helper()
	in, err := entity.NewStandaloneIncome(f.user, "Pix", cents(c), d)
	if err != nil {
		f.t.Fatal(err)
	}
	f.data.Incomes = append(f.data.Incomes, in)
	return in
}

func (f *receivableFixture) lines() []service.ReceivableLine {
	return service.ReceivableLines(service.ReceivableInput{
		Data: f.data, Assignments: f.assigns, Today: today, Horizon: ym(2027, time.November),
	})
}

func owed(lines []service.ReceivableLine, status valueobject.ReceivableStatus) []service.ReceivableLine {
	var out []service.ReceivableLine
	for _, l := range lines {
		if l.Status == status {
			out = append(out, l)
		}
	}
	return out
}

func amounts(lines []service.ReceivableLine) []int64 {
	out := make([]int64, len(lines))
	for i, l := range lines {
		out[i] = l.Amount.Cents
	}
	return out
}

func sameCents(t *testing.T, name string, got, want []int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s: got %v, want %v", name, got, want)
			return
		}
	}
}

func summary(f *receivableFixture) service.ReceivableSummary {
	return service.SummarizeReceivables(f.lines(), []valueobject.ID{f.tag})[0]
}

func TestReceivableLinesAcceptance(t *testing.T) {
	f := newReceivableFixture(t)
	e := f.credit(71052, date(2026, 11, 20), valueobject.Purchase, 3)
	f.assign(valueobject.TaggedExpense, e.Expense.ID, f.tag, nil)

	lines := f.lines()
	sameCents(t, "due", amounts(owed(lines, valueobject.ReceivableDue)), []int64{23684})
	sameCents(t, "upcoming", amounts(owed(lines, valueobject.ReceivableUpcoming)), []int64{23684, 23684})
	first := owed(lines, valueobject.ReceivableDue)[0]
	if first.Item.Installment == nil || first.Item.Installment.Number != 1 || first.SeriesID != nil || first.Share != nil {
		t.Errorf("first line: %+v", first)
	}
	s := summary(f)
	if s.Due.Cents != 23684 || s.Upcoming.Cents != 47368 || s.Repaid.Cents != 0 || s.Balance.Cents != 23684 {
		t.Errorf("summary: %+v", s)
	}
}

func TestReceivableLinesBillBoundary(t *testing.T) {
	f := newReceivableFixture(t)
	// Purchase on 2026-11-20 -> bills Dec (due 15th, still "due"), Jan, Feb.
	e := f.credit(30000, date(2026, 11, 20), valueobject.Purchase, 3)
	f.assign(valueobject.TaggedExpense, e.Expense.ID, f.tag, nil)
	dueCash := f.cash(1000, date(2026, 12, 9), valueobject.Purchase)
	nextCash := f.cash(2000, date(2026, 12, 10), valueobject.Purchase)
	f.assign(valueobject.TaggedExpense, dueCash.ID, f.tag, nil)
	f.assign(valueobject.TaggedExpense, nextCash.ID, f.tag, nil)

	for _, l := range f.lines() {
		want := valueobject.ReceivableUpcoming
		switch {
		case l.Item.SourceID == dueCash.ID, l.Item.Installment != nil && l.Item.Installment.Number == 1:
			want = valueobject.ReceivableDue
		}
		if l.Status != want {
			t.Errorf("%s %v: %s, want %s", l.Item.Description, l.Item.Date, l.Status, want)
		}
	}
}

func TestReceivableLinesRecurringStatusAndSeries(t *testing.T) {
	f := newReceivableFixture(t)
	onAccount := f.recurring(3990, date(2026, 12, 8), true) // the closing day: bill of Jan 2027
	cash := f.recurring(1000, date(2026, 12, 5), false)
	f.assign(valueobject.TaggedRecurringExpense, onAccount.SeriesID, f.tag, nil)
	f.assign(valueobject.TaggedRecurringExpense, cash.SeriesID, f.tag, nil)

	var sawAccount, sawCash bool
	for _, l := range f.lines() {
		if l.SeriesID == nil || *l.SeriesID != l.Item.SourceID {
			t.Fatalf("recurring line without its series: %+v", l)
		}
		if !l.Item.Date.Equal(date(2026, 12, 5)) && !l.Item.Date.Equal(date(2026, 12, 8)) {
			continue
		}
		switch l.Item.SourceID {
		case onAccount.ID:
			sawAccount = true
			if l.Status != valueobject.ReceivableUpcoming {
				t.Errorf("on account, bill of January: %s", l.Status)
			}
		case cash.ID:
			sawCash = true
			if l.Status != valueobject.ReceivableDue {
				t.Errorf("not on an account, dated before today: %s", l.Status)
			}
		}
	}
	if !sawAccount || !sawCash {
		t.Error("missing the December occurrences")
	}
}

func TestReceivableLinesHorizon(t *testing.T) {
	f := newReceivableFixture(t)
	long := f.credit(240000, date(2026, 11, 20), valueobject.Purchase, 24)
	re := f.recurring(1000, date(2026, 12, 5), false)
	in, _ := entity.NewRecurringIncome(f.user, "Salary", cents(500000), f.monthly(date(2026, 12, 5)))
	f.data.Incomes = append(f.data.Incomes, in)
	f.assign(valueobject.TaggedExpense, long.Expense.ID, f.tag, nil)
	f.assign(valueobject.TaggedRecurringExpense, re.SeriesID, f.tag, nil)
	f.assign(valueobject.TaggedIncome, in.SeriesID, f.tag, nil)

	var installments, occurrences, repayments int
	var lastOcc, lastIncome valueobject.YearMonth
	for _, l := range f.lines() {
		switch l.Item.Kind {
		case service.InstallmentItem:
			installments++
		case service.RecurringExpenseItem:
			occurrences++
			lastOcc = l.Item.Competence
		case service.RecurringIncomeItem:
			repayments++
			lastIncome = l.Item.Competence
		}
	}
	if installments != 24 {
		t.Errorf("installments: %d", installments)
	}
	if occurrences != 12 || lastOcc != ym(2027, time.November) {
		t.Errorf("occurrences: %d, last %v", occurrences, lastOcc)
	}
	if repayments != 12 || lastIncome != ym(2027, time.November) {
		t.Errorf("recurring income: %d, last %v", repayments, lastIncome)
	}
}

func TestReceivableLinesSharesOnInstallments(t *testing.T) {
	f := newReceivableFixture(t)
	half := f.credit(10000, date(2026, 11, 20), valueobject.Purchase, 3)
	fix := f.credit(10000, date(2026, 11, 20), valueobject.Purchase, 3)
	f.assign(valueobject.TaggedExpense, half.Expense.ID, f.tag, pctShare(t, "50"))
	f.assign(valueobject.TaggedExpense, fix.Expense.ID, f.tag, fixedShare(t, "40.00"))

	var gotHalf, gotFix []service.ReceivableLine
	for _, l := range f.lines() {
		if l.Item.SourceID == half.Expense.ID {
			gotHalf = append(gotHalf, l)
		} else {
			gotFix = append(gotFix, l)
		}
	}
	sameCents(t, "50%", amounts(gotHalf), []int64{1667, 1667, 1666})
	sameCents(t, "fixed", amounts(gotFix), []int64{1334, 1333, 1333})
	if gotHalf[0].Share == nil || gotHalf[0].Item.Amount.Cents != -3334 {
		t.Errorf("line keeps the share and the full installment: %+v", gotHalf[0])
	}
}

func TestReceivableLinesSharesOnRecurring(t *testing.T) {
	f := newReceivableFixture(t)
	re := f.recurring(3990, date(2026, 12, 5), false)
	f.assign(valueobject.TaggedRecurringExpense, re.SeriesID, f.tag, pctShare(t, "33.33"))
	fx := f.recurring(5000, date(2026, 12, 6), false)
	f.assign(valueobject.TaggedRecurringExpense, fx.SeriesID, f.tag, fixedShare(t, "30.00"))

	// Dec 5 of the percent one raised to 50.00; Jan 6 of the fixed one lowered to 20.00;
	// Feb 6 of the fixed one skipped.
	raise := cents(5000)
	o1, err := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, re.ID, re.Recurrence, date(2026, 12, 5), &raise, false)
	if err != nil {
		t.Fatal(err)
	}
	low := cents(2000)
	o2, _ := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, fx.ID, fx.Recurrence, date(2027, 1, 6), &low, false)
	o3, _ := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, fx.ID, fx.Recurrence, date(2027, 2, 6), nil, true)
	f.data.Overrides = []entity.OccurrenceOverride{o1, o2, o3}

	get := func(src valueobject.ID, d time.Time) (int64, bool) {
		for _, l := range f.lines() {
			if l.Item.SourceID == src && l.Item.Date.Equal(d) {
				return l.Amount.Cents, true
			}
		}
		return 0, false
	}
	if v, _ := get(re.ID, date(2027, 1, 5)); v != 1330 {
		t.Errorf("33.33%% of 39.90: %d", v)
	}
	if v, _ := get(re.ID, date(2026, 12, 5)); v != 1667 { // 33.33% of 50.00 = 16.665 -> 16.67
		t.Errorf("percent of the override: %d", v)
	}
	if v, _ := get(fx.ID, date(2026, 12, 6)); v != 3000 {
		t.Errorf("fixed: %d", v)
	}
	if v, _ := get(fx.ID, date(2027, 1, 6)); v != 2000 {
		t.Errorf("fixed capped by the override: %d", v)
	}
	if _, ok := get(fx.ID, date(2027, 2, 6)); ok {
		t.Error("a skipped occurrence has no line")
	}
}

func TestReceivableLinesFixedShareCappedByOlderSegment(t *testing.T) {
	f := newReceivableFixture(t)
	re := f.recurring(5000, date(2026, 11, 6), false)
	ended, next, err := re.SplitAt(date(2026, 12, 6), entity.RecurringExpenseChanges{Amount: ptr(cents(2000))})
	if err != nil {
		t.Fatal(err)
	}
	f.data.RecurringExpenses = []entity.RecurringExpense{ended, next}
	f.assign(valueobject.TaggedRecurringExpense, re.SeriesID, f.tag, fixedShare(t, "30.00"))

	var got []int64
	for _, l := range f.lines() {
		if l.Item.Competence == ym(2026, 11) || l.Item.Competence == ym(2026, 12) {
			got = append(got, l.Amount.Cents)
		}
	}
	sameCents(t, "Nov (old segment) and Dec (new, lower)", got, []int64{3000, 2000})
}

func TestReceivableLinesRefunds(t *testing.T) {
	f := newReceivableFixture(t)
	buy := f.cash(10000, date(2026, 12, 1), valueobject.Purchase)
	tagged := f.cash(10000, date(2026, 12, 2), valueobject.Refund)
	f.cash(5000, date(2026, 12, 3), valueobject.Refund) // untagged
	f.assign(valueobject.TaggedExpense, buy.ID, f.tag, nil)
	f.assign(valueobject.TaggedExpense, tagged.ID, f.tag, nil)

	lines := f.lines()
	if len(lines) != 2 {
		t.Fatalf("lines: %d", len(lines))
	}
	if lines[1].Amount.Cents != -10000 || !lines[1].Item.Refund {
		t.Errorf("refund line: %+v", lines[1])
	}
	if s := summary(f); s.Due.Cents != 0 {
		t.Errorf("due: %+v", s)
	}
}

func TestReceivableLinesRepayments(t *testing.T) {
	f := newReceivableFixture(t)
	other := newID(t)
	one := f.income(30000, date(2026, 12, 9))
	two := f.income(10001, date(2026, 12, 1))
	future := f.income(5000, date(2026, 12, 10))
	f.assign(valueobject.TaggedIncome, one.SeriesID, f.tag, nil)
	f.assign(valueobject.TaggedIncome, two.SeriesID, f.tag, nil)
	f.assign(valueobject.TaggedIncome, two.SeriesID, other, nil)
	f.assign(valueobject.TaggedIncome, future.SeriesID, f.tag, nil)

	first, second := f.tag, other
	if second.String() < first.String() {
		first, second = second, first
	}
	got := map[valueobject.ID]int64{}
	for _, tagID := range []valueobject.ID{f.tag, other} {
		for _, l := range f.lines() {
			if l.TagID == tagID && l.Item.SourceID == two.ID {
				got[tagID] = l.Amount.Cents
			}
		}
	}
	if got[first] != 5001 || got[second] != 5000 {
		t.Errorf("split by tag ID order: %v (first %s)", got, first)
	}

	var received, expected []service.ReceivableLine
	for _, l := range f.lines() {
		if l.TagID != f.tag {
			continue
		}
		switch l.Status {
		case valueobject.ReceivableReceived:
			received = append(received, l)
		case valueobject.ReceivableExpected:
			expected = append(expected, l)
		}
	}
	if len(received) != 2 || len(expected) != 1 || expected[0].Amount.Cents != 5000 {
		t.Fatalf("received %d, expected %d", len(received), len(expected))
	}
	if one := owed(f.lines(), valueobject.ReceivableReceived); one[len(one)-1].Share != nil || one[len(one)-1].SeriesID != nil {
		t.Errorf("a standalone repayment has no share nor series: %+v", one[len(one)-1])
	}
	s := summary(f)
	if want := 30000 + got[f.tag]; s.Repaid.Cents != want || s.Balance.Cents != -want {
		t.Errorf("summary: %+v, want repaid %d", s, want)
	}
}

func TestReceivableLinesSeriesCoverEverySegment(t *testing.T) {
	f := newReceivableFixture(t)
	re := f.recurring(1000, date(2026, 10, 6), false)
	ended, next, err := re.SplitAt(date(2026, 12, 6), entity.RecurringExpenseChanges{Amount: ptr(cents(2000))})
	if err != nil {
		t.Fatal(err)
	}
	f.data.RecurringExpenses = []entity.RecurringExpense{ended, next}
	f.assign(valueobject.TaggedRecurringExpense, re.SeriesID, f.tag, nil)

	var segments = map[valueobject.ID]bool{}
	for _, l := range f.lines() {
		segments[l.Item.SourceID] = true
		if *l.SeriesID != re.SeriesID {
			t.Errorf("series: %+v", l)
		}
	}
	if len(segments) != 2 {
		t.Errorf("both segments should have lines: %d", len(segments))
	}
}

func TestReceivableLinesIgnoreUntaggedAndOtherTags(t *testing.T) {
	f := newReceivableFixture(t)
	f.cash(1000, date(2026, 12, 1), valueobject.Purchase)
	mine := f.cash(2000, date(2026, 12, 2), valueobject.Purchase)
	f.assign(valueobject.TaggedExpense, mine.ID, f.tag, pctShare(t, "50"))
	second := newID(t)
	f.assign(valueobject.TaggedExpense, mine.ID, second, pctShare(t, "50"))

	lines := f.lines()
	if len(lines) != 2 {
		t.Fatalf("one line per tag on the tagged expense: %d", len(lines))
	}
	if lines[0].Amount.Cents+lines[1].Amount.Cents != 2000 || lines[0].TagID == lines[1].TagID {
		t.Errorf("lines: %+v", lines)
	}
	// A different tag asked for sees only its own line.
	if got := service.SummarizeReceivables(lines, []valueobject.ID{newID(t)}); got[0].Due.Cents != 0 {
		t.Errorf("unknown tag: %+v", got)
	}
}

func TestSummarizeReceivables(t *testing.T) {
	f := newReceivableFixture(t)
	buy := f.cash(10000, date(2026, 12, 1), valueobject.Purchase)
	future := f.cash(7000, date(2026, 12, 20), valueobject.Purchase)
	paid := f.income(15000, date(2026, 12, 5))
	later := f.income(900, date(2026, 12, 30))
	f.assign(valueobject.TaggedExpense, buy.ID, f.tag, nil)
	f.assign(valueobject.TaggedExpense, future.ID, f.tag, nil)
	f.assign(valueobject.TaggedIncome, paid.SeriesID, f.tag, nil)
	f.assign(valueobject.TaggedIncome, later.SeriesID, f.tag, nil)

	idle, quiet := newID(t), f.tag
	got := service.SummarizeReceivables(f.lines(), []valueobject.ID{idle, quiet})
	if got[0].TagID != idle || got[1].TagID != quiet {
		t.Fatalf("order: %+v", got)
	}
	if z := got[0]; z.Due.Cents != 0 || z.Upcoming.Cents != 0 || z.Repaid.Cents != 0 || z.Balance.Cents != 0 {
		t.Errorf("tag without lines: %+v", z)
	}
	if s := got[1]; s.Due.Cents != 10000 || s.Upcoming.Cents != 7000 || s.Repaid.Cents != 15000 || s.Balance.Cents != -5000 {
		t.Errorf("repaid ahead: %+v", s)
	}
}

func TestReceivableLinesOrderIsChronologicalAndStable(t *testing.T) {
	f := newReceivableFixture(t)
	for _, d := range []time.Time{date(2026, 12, 3), date(2026, 12, 1), date(2026, 12, 2)} {
		e := f.cash(1000, d, valueobject.Purchase)
		f.assign(valueobject.TaggedExpense, e.ID, f.tag, nil)
	}
	in := f.income(500, date(2026, 12, 2))
	f.assign(valueobject.TaggedIncome, in.SeriesID, f.tag, nil)

	a, b := f.lines(), f.lines()
	for i := range a {
		if a[i].Item.SourceID != b[i].Item.SourceID {
			t.Fatal("order changes between calls")
		}
		if i > 0 && a[i-1].Item.Date.After(a[i].Item.Date) {
			t.Errorf("not chronological at %d", i)
		}
	}
	if a[1].Item.Kind != service.StandaloneIncomeItem {
		t.Errorf("on the same date incomes come before expenses: %v", a[1].Item.Kind)
	}
}
