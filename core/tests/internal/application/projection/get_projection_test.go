package projection_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetProjectionDefaultsToTheCurrentMonth(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	accountID := f.seed(t, ctx)

	got, err := f.get.Execute(ctx, dto.GetProjectionRequestDTO{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Months) != 1 || got.Page.Next != nil || got.Page.From != "2026-12" || got.Page.To != "2026-12" {
		t.Fatalf("page = %+v, %d months", got.Page, len(got.Months))
	}
	if got.Bounds.First != "2026-06" || got.Bounds.Last != "2027-11" {
		t.Errorf("bounds = %+v", got.Bounds)
	}

	dec := got.Months[0]
	// Before December: 6 salaries (Jun–Nov) and 2 rents (Oct, Nov).
	want := dto.MonthProjectionDTO{
		Competence: "2026-12", Status: "CURRENT",
		PreviousBalance: "27000.00", Income: "5000.00", Expenses: "1600.00", Balance: "30400.00",
	}
	if dec.Competence != want.Competence || dec.Status != want.Status || dec.PreviousBalance != want.PreviousBalance ||
		dec.Income != want.Income || dec.Expenses != want.Expenses || dec.Balance != want.Balance {
		t.Errorf("December = %+v, want %+v", dec, want)
	}
	if e := dec.Breakdown.Expenses; e.Cash != "100.00" || e.Recurring != "1500.00" || len(e.Bills) != 0 {
		t.Errorf("December breakdown = %+v", e)
	}

	jan, err := f.get.Execute(ctx, dto.GetProjectionRequestDTO{From: "2027-01", To: "2027-01"})
	if err != nil {
		t.Fatal(err)
	}
	bills := jan.Months[0].Breakdown.Expenses.Bills
	if len(bills) != 1 || bills[0].BankAccountID != accountID || bills[0].BankCode != "nubank" ||
		bills[0].Nickname == nil || *bills[0].Nickname != "PJ" || bills[0].Total != "139.90" {
		t.Errorf("January bills = %+v", bills)
	}
	if jan.Months[0].Status != "FUTURE" || jan.Months[0].PreviousBalance != "30400.00" {
		t.Errorf("January = %+v", jan.Months[0])
	}
}

func TestGetProjectionPages(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.seed(t, ctx)

	t.Run("to is lowered to the last month", func(t *testing.T) {
		got, err := f.get.Execute(ctx, dto.GetProjectionRequestDTO{To: "2030-01"})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Months) != 12 || got.Page.To != "2027-11" || got.Page.Next != nil {
			t.Errorf("page = %+v, %d months", got.Page, len(got.Months))
		}
		if got.Months[11].Competence != "2027-11" {
			t.Errorf("last month = %s", got.Months[11].Competence)
		}
	})

	t.Run("from is raised to the first record and pages chain", func(t *testing.T) {
		req := dto.GetProjectionRequestDTO{From: "2020-01", To: "2027-02", Limit: ts.Ptr(3)}
		var months []dto.MonthProjectionDTO
		for pages := 0; ; pages++ {
			if pages > 10 {
				t.Fatal("pages don't end")
			}
			got, err := f.get.Execute(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			if pages == 0 && got.Page.From != "2026-06" {
				t.Errorf("from should be raised to 2026-06, got %s", got.Page.From)
			}
			if len(got.Months) > 3 {
				t.Fatalf("page of %d months", len(got.Months))
			}
			months = append(months, got.Months...)
			if got.Page.Next == nil {
				break
			}
			req.From = *got.Page.Next
		}
		if len(months) != 9 || months[0].Competence != "2026-06" || months[8].Competence != "2027-02" {
			t.Fatalf("got %d months from %s", len(months), months[0].Competence)
		}
		if months[0].PreviousBalance != "0.00" || months[0].Status != "PAST" {
			t.Errorf("first month = %+v", months[0])
		}
		for i := 1; i < len(months); i++ {
			if months[i].PreviousBalance != months[i-1].Balance {
				t.Errorf("%s starts from %s, but %s ended with %s",
					months[i].Competence, months[i].PreviousBalance, months[i-1].Competence, months[i-1].Balance)
			}
		}
	})

	t.Run("a range before the first record has no months", func(t *testing.T) {
		got, err := f.get.Execute(ctx, dto.GetProjectionRequestDTO{From: "2025-01", To: "2025-12"})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Months) != 0 || got.Page.Next != nil {
			t.Errorf("got %+v", got)
		}
	})
}

func TestGetProjectionValidation(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	for name, req := range map[string]dto.GetProjectionRequestDTO{
		"bad from":            {From: "2026-13"},
		"bad to":              {To: "dec"},
		"to before from":      {From: "2027-01", To: "2026-12"},
		"limit too big":       {Limit: ts.Ptr(25)},
		"negative limit":      {Limit: ts.Ptr(-1)},
		"from after the last": {From: "2027-12", To: "2027-12"},
	} {
		if _, err := f.get.Execute(ctx, req); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestGetProjectionOnlySeesTheUsersRecords(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.seed(t, ctx)
	other, _ := ts.UserContext(t)

	got, err := f.get.Execute(other, dto.GetProjectionRequestDTO{To: "2027-11"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds.First != "2026-12" {
		t.Errorf("without records the first month is the current one, got %s", got.Bounds.First)
	}
	for _, m := range got.Months {
		if m.Balance != "0.00" || m.Income != "0.00" || m.Expenses != "0.00" {
			t.Errorf("%s = %+v", m.Competence, m)
		}
	}
	if _, err := f.get.Execute(t.Context(), dto.GetProjectionRequestDTO{}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("without a user: %v", err)
	}
}

func TestGetProjectionExplicitLimitMustBeInRange(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.seed(t, ctx)
	for _, limit := range []int{0, -1, 25} {
		if _, err := f.get.Execute(ctx, dto.GetProjectionRequestDTO{Limit: ts.Ptr(limit)}); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("limit %d = %v, want a validation error", limit, err)
		}
	}
	got, err := f.get.Execute(ctx, dto.GetProjectionRequestDTO{From: "2026-06", To: "2027-11"})
	if err != nil || len(got.Months) != 12 {
		t.Errorf("an absent limit is 12 months: %d, %v", len(got.Months), err)
	}
	if _, err := f.get.Execute(ctx, dto.GetProjectionRequestDTO{Limit: ts.Ptr(24)}); err != nil {
		t.Errorf("limit 24: %v", err)
	}
}
