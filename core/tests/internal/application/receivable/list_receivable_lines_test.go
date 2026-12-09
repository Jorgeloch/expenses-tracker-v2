package receivable_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	expensedto "github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable/dto"
	recurringdto "github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListReceivableLinesNewestFirst(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	account := f.account(t, ctx)
	luiza := f.tag(t, ctx, "Luiza", true)
	f.purchase(t, ctx, account, "710.52", "2026-11-20", 3, ref(luiza.ID))
	f.repayment(t, ctx, "236.84", "2026-12-09", ref(luiza.ID))

	page, err := f.lines.Execute(ctx, dto.ListReceivableLinesRequestDTO{TagID: luiza.ID})
	if err != nil || len(page.Items) != 4 || page.TotalItems != 4 {
		t.Fatalf("lines = %+v, %v", page, err)
	}
	want := []struct{ kind, status, installment string }{
		{"INSTALLMENT", "UPCOMING", "3/3"}, {"INSTALLMENT", "UPCOMING", "2/3"},
		{"INCOME", "RECEIVED", ""}, {"INSTALLMENT", "DUE", "1/3"},
	}
	for i, w := range want {
		l := page.Items[i]
		inst := ""
		if l.Installment != nil {
			inst = *l.Installment
		}
		if l.Kind != w.kind || l.Status != w.status || inst != w.installment {
			t.Errorf("line %d = %+v, want %+v", i, l, w)
		}
	}
	first := page.Items[3]
	if first.Amount != "236.84" || first.ItemAmount != "236.84" || first.Month != "2026-12" || first.Date != "2026-11-20" ||
		first.Share != nil || first.SeriesID != nil || first.Description != "Phone" {
		t.Errorf("first installment = %+v", first)
	}
}

func TestListReceivableLinesFilters(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	account := f.account(t, ctx)
	luiza := f.tag(t, ctx, "Luiza", true)
	f.purchase(t, ctx, account, "710.52", "2026-11-20", 3, ref(luiza.ID))
	f.repayment(t, ctx, "10.00", "2026-12-20", ref(luiza.ID))

	count := func(in dto.ListReceivableLinesRequestDTO) int {
		in.TagID = luiza.ID
		page, err := f.lines.Execute(ctx, in)
		if err != nil {
			t.Fatalf("%+v: %v", in, err)
		}
		return len(page.Items)
	}
	if n := count(dto.ListReceivableLinesRequestDTO{Status: "DUE"}); n != 1 {
		t.Errorf("DUE = %d", n)
	}
	if n := count(dto.ListReceivableLinesRequestDTO{Status: "UPCOMING"}); n != 2 {
		t.Errorf("UPCOMING = %d", n)
	}
	if n := count(dto.ListReceivableLinesRequestDTO{Status: "EXPECTED"}); n != 1 {
		t.Errorf("EXPECTED = %d", n)
	}
	if n := count(dto.ListReceivableLinesRequestDTO{From: "2027-01", To: "2027-01"}); n != 1 {
		t.Errorf("January = %d", n)
	}
	if n := count(dto.ListReceivableLinesRequestDTO{From: "2027-01"}); n != 2 {
		t.Errorf("from January = %d", n)
	}
	if n := count(dto.ListReceivableLinesRequestDTO{To: "2026-12"}); n != 2 {
		t.Errorf("up to December = %d", n)
	}
	page, _ := f.lines.Execute(ctx, dto.ListReceivableLinesRequestDTO{TagID: luiza.ID, PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(2), PageSize: ts.Ptr(3)}})
	if len(page.Items) != 1 || page.TotalItems != 4 || page.TotalPages != 2 {
		t.Errorf("page 2 = %+v", page)
	}
}

func TestListReceivableLinesShareAndSeries(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	account := f.account(t, ctx)
	luiza := f.tag(t, ctx, "Luiza", true)
	f.purchase(t, ctx, account, "100.00", "2026-11-20", 1, refPercent(luiza.ID, "50"))
	accountID := account.ID.String()
	re, err := f.recur.Execute(ctx, recurringdto.CreateRecurringExpenseRequestDTO{
		Description: "Streaming", Amount: "40.00", BankAccountID: &accountID,
		Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-12-01"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.tagRec.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: re.ID, Tags: []appdto.TagRefDTO{ref(luiza.ID)}}); err != nil {
		t.Fatal(err)
	}

	page, err := f.lines.Execute(ctx, dto.ListReceivableLinesRequestDTO{TagID: luiza.ID, PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(100)}})
	if err != nil {
		t.Fatal(err)
	}
	var sawShare, sawSeries bool
	for _, l := range page.Items {
		switch l.Kind {
		case "INSTALLMENT":
			sawShare = l.Share != nil && *l.Share.Percent == "50.00" && l.ItemAmount == "100.00" && l.Amount == "50.00"
		case "RECURRING_EXPENSE":
			if l.SeriesID != nil && *l.SeriesID == re.SeriesID && l.SourceID == re.ID && l.Amount == "40.00" {
				sawSeries = true
			}
		}
	}
	if !sawShare || !sawSeries {
		t.Errorf("share line %v, series line %v: %+v", sawShare, sawSeries, page.Items)
	}
}

func TestListReceivableLinesRefundIsNegative(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	account := f.account(t, ctx)
	luiza := f.tag(t, ctx, "Luiza", true)
	accountID := account.ID.String()
	e, err := f.expenses.Execute(ctx, expensedto.CreateExpenseRequestDTO{
		Description: "Return", Amount: "30.00", Method: "CREDIT", Kind: "REFUND", Date: "2026-11-21", BankAccountID: &accountID, Installments: ts.Ptr(1),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.tagExp.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: []appdto.TagRefDTO{ref(luiza.ID)}}); err != nil {
		t.Fatal(err)
	}
	page, _ := f.lines.Execute(ctx, dto.ListReceivableLinesRequestDTO{TagID: luiza.ID})
	if len(page.Items) != 1 || page.Items[0].Amount != "-30.00" || page.Items[0].ItemAmount != "30.00" || !page.Items[0].Refund {
		t.Errorf("refund line = %+v", page.Items)
	}
}

func TestListReceivableLinesErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	luiza := f.tag(t, ctx, "Luiza", true)
	trip := f.tag(t, ctx, "Trip", false)

	notFound := map[string]string{"malformed": "nope", "unknown": "0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c99", "non-person": trip.ID}
	for name, id := range notFound {
		if _, err := f.lines.Execute(ctx, dto.ListReceivableLinesRequestDTO{TagID: id}); !errors.Is(err, domainerr.ErrNotFound) {
			t.Errorf("%s tag = %v, want not found", name, err)
		}
	}
	if _, err := f.lines.Execute(other, dto.ListReceivableLinesRequestDTO{TagID: luiza.ID}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's tag = %v, want not found", err)
	}
	invalid := []dto.ListReceivableLinesRequestDTO{
		{TagID: luiza.ID, From: "2026-13"}, {TagID: luiza.ID, To: "x"},
		{TagID: luiza.ID, From: "2027-02", To: "2027-01"}, {TagID: luiza.ID, Status: "due"},
		{TagID: luiza.ID, PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(-1)}},
	}
	for _, in := range invalid {
		if _, err := f.lines.Execute(ctx, in); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%+v = %v, want validation error", in, err)
		}
	}
	if _, err := f.lines.Execute(t.Context(), dto.ListReceivableLinesRequestDTO{TagID: luiza.ID}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("no actor = %v", err)
	}
}

func TestListReceivableLinesSplitsSharedRepaymentAmongEveryPerson(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	luiza := f.tag(t, ctx, "Luiza", true) // created first
	bob := f.tag(t, ctx, "Bob", true)
	f.repayment(t, ctx, "100.01", "2026-12-01", ref(luiza.ID), ref(bob.ID))

	for id, want := range map[string]string{luiza.ID: "50.01", bob.ID: "50.00"} {
		page, err := f.lines.Execute(ctx, dto.ListReceivableLinesRequestDTO{TagID: id})
		if err != nil || len(page.Items) != 1 {
			t.Fatalf("lines of %s = %+v, %v", id, page, err)
		}
		if l := page.Items[0]; l.Status != "RECEIVED" || l.Amount != want || l.ItemAmount != "100.01" {
			t.Errorf("line of %s = %+v, want a RECEIVED part of %s", id, l, want)
		}
	}
}
