package expense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCreateCreditExpenseGeneratesInstallments(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, c := f.accountWithCard(t, ctx)

	got, err := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{
		Description: "Notebook", Amount: "100.00", Method: "CREDIT", Date: "2026-11-20",
		BankAccountID: ts.Ptr(a.ID.String()), CardID: ts.Ptr(c.ID.String()), Installments: ts.Ptr(3),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.Kind != "PURCHASE" || got.Source != "MANUAL" || *got.CardID != c.ID.String() || len(got.Installments) != 3 {
		t.Fatalf("unexpected expense %+v", got)
	}
	want := [][2]string{{"33.34", "2026-12"}, {"33.33", "2027-01"}, {"33.33", "2027-02"}}
	for i, in := range got.Installments {
		if in.Amount != want[i][0] || in.Competence != want[i][1] || in.Number != i+1 || in.Total != 3 {
			t.Errorf("installment %d = %+v", i+1, in)
		}
	}
	stored, _ := f.get.Execute(ctx, got.ID)
	if len(stored.Installments) != 3 {
		t.Errorf("installments not stored: %+v", stored)
	}
}

func TestCreateCashExpense(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	got, err := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "Market", Amount: "50.10", Method: "CASH", Date: "2026-11-20"})
	if err != nil || got.Method != "CASH" || got.BankAccountID != nil || len(got.Installments) != 0 {
		t.Fatalf("create = %+v, %v", got, err)
	}
}

func TestCreateExpenseErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, _ := f.accountWithCard(t, ctx)
	_, foreignCard := f.accountWithCard(t, ctx)
	account := ts.Ptr(a.ID.String())
	base := func(change func(*dto.CreateExpenseRequestDTO)) dto.CreateExpenseRequestDTO {
		in := dto.CreateExpenseRequestDTO{Description: "X", Amount: "10.00", Method: "CREDIT", Date: "2026-11-20", BankAccountID: account}
		change(&in)
		return in
	}

	tests := map[string]struct {
		in   dto.CreateExpenseRequestDTO
		want error
	}{
		"credit without account":  {base(func(in *dto.CreateExpenseRequestDTO) { in.BankAccountID = nil }), domainerr.ErrValidation},
		"cash with account":       {base(func(in *dto.CreateExpenseRequestDTO) { in.Method = "CASH" }), domainerr.ErrValidation},
		"card of another account": {base(func(in *dto.CreateExpenseRequestDTO) { in.CardID = ts.Ptr(foreignCard.ID.String()) }), domainerr.ErrValidation},
		"unknown account":         {base(func(in *dto.CreateExpenseRequestDTO) { in.BankAccountID = ts.Ptr("nope") }), domainerr.ErrNotFound},
		"bad method":              {base(func(in *dto.CreateExpenseRequestDTO) { in.Method = "PIX" }), domainerr.ErrValidation},
		"bad amount":              {base(func(in *dto.CreateExpenseRequestDTO) { in.Amount = "10,00" }), domainerr.ErrValidation},
		"bad date":                {base(func(in *dto.CreateExpenseRequestDTO) { in.Date = "20/11/2026" }), domainerr.ErrValidation},
		"bad kind":                {base(func(in *dto.CreateExpenseRequestDTO) { in.Kind = "compra" }), domainerr.ErrValidation},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := f.create.Execute(ctx, tt.in); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
	if list, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{})); len(list) != 0 {
		t.Errorf("failed creates must store nothing, found %d", len(list))
	}
}

func TestCreateExpenseRunsTheTagRules(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	uber := f.tag(t, ctx, "Transport", false)
	rule := f.rule(t, ctx, "uber", uber)

	got, err := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "DL *UberRides", Amount: "10.00", Method: "CASH", Date: "2026-11-20"})
	if err != nil || len(got.Tags) != 1 || got.Tags[0].Name != "Transport" || got.Tags[0].Source != "RULE" || *got.Tags[0].RuleID != rule.ID.String() {
		t.Fatalf("create = %+v, %v; want the rule tag", got, err)
	}
	stored, _ := f.get.Execute(ctx, got.ID)
	if len(stored.Tags) != 1 {
		t.Errorf("the tag wasn't stored: %+v", stored.Tags)
	}

	plain, err := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "Market", Amount: "10.00", Method: "CASH", Date: "2026-11-20"})
	if err != nil || plain.Tags == nil || len(plain.Tags) != 0 {
		t.Errorf("no matching rule: tags = %#v, %v; want an empty list", plain.Tags, err)
	}
}
