package bankaccount_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos  *ts.Repositories
	create bankaccount.CreateBankAccount
	list   bankaccount.ListBankAccounts
	get    bankaccount.GetBankAccount
	update bankaccount.UpdateBankAccount
	delete bankaccount.DeleteBankAccount
}

func newFixture() fixture {
	r := ts.NewRepositories()
	return fixture{
		repos:  r,
		create: bankaccount.CreateBankAccount{Accounts: r.BankAccounts, Banks: r.Banks},
		list:   bankaccount.ListBankAccounts{Accounts: r.BankAccounts},
		get:    bankaccount.GetBankAccount{Accounts: r.BankAccounts},
		update: bankaccount.UpdateBankAccount{Accounts: r.BankAccounts, Tx: r.Tx},
		delete: bankaccount.DeleteBankAccount{Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, RecurringExpenses: r.RecurringExpenses, TagRules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},
	}
}

func (f fixture) mustCreate(t *testing.T, ctx context.Context) dto.BankAccountDTO {
	t.Helper()
	a, err := f.create.Execute(ctx, dto.CreateBankAccountRequestDTO{BankCode: "nubank", Nickname: "Personal", ClosingDay: 1, DueDay: 9})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return a
}
