package v1

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
)

// Repositories are the persistence ports the use cases need.
type Repositories struct {
	Users             repository.IUserRepository
	Banks             repository.IBankRepository
	BankAccounts      repository.IBankAccountRepository
	Cards             repository.ICardRepository
	Expenses          repository.IExpenseRepository
	Incomes           repository.IIncomeRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
	InvoiceImports    repository.IInvoiceImportRepository
	Tx                application.TxManager
}

// TokenService issues and verifies access tokens.
type TokenService interface {
	application.TokenIssuer
	shared.TokenVerifier
}

// Services are the other ports the use cases need.
type Services struct {
	Hasher application.PasswordHasher
	Tokens TokenService
	// DummyHash is compared on logins with an unknown email (see user.LoginUser).
	DummyHash string
	// Clock is nil in production (time.Now); tests set it.
	Clock application.Clock
	// Imports are the ports of the background invoice processing.
	Imports ImportServices
}

// ImportServices are the ports of the invoice import processing.
type ImportServices struct {
	Parser application.InvoiceParser
	Queue  application.JobQueue
	Hub    application.ProgressHub
	Files  application.FileStore
	// MaxBytes caps an uploaded PDF; 0 uses invoiceimport.DefaultMaxUploadBytes.
	MaxBytes int64
}

// BuildDeps wires every v1 use case. The real server (cmd/api) and the HTTP tests use it,
// so both always run the same wiring.
func BuildDeps(r Repositories, s Services) Deps {
	return Deps{
		RegisterUser: user.RegisterUser{Users: r.Users, Hasher: s.Hasher, Tokens: s.Tokens, Tx: r.Tx},
		LoginUser:    user.LoginUser{Users: r.Users, Hasher: s.Hasher, Tokens: s.Tokens, DummyHash: s.DummyHash},
		GetMe:        user.GetMe{Users: r.Users},
		UpdateMe:     user.UpdateMe{Users: r.Users, Tx: r.Tx},
		DeleteMe:     user.DeleteMe{Users: r.Users, Tx: r.Tx},

		ListBanks: bank.ListBanks{Banks: r.Banks},

		CreateBankAccount: bankaccount.CreateBankAccount{Accounts: r.BankAccounts, Banks: r.Banks},
		ListBankAccounts:  bankaccount.ListBankAccounts{Accounts: r.BankAccounts},
		GetBankAccount:    bankaccount.GetBankAccount{Accounts: r.BankAccounts},
		UpdateBankAccount: bankaccount.UpdateBankAccount{Accounts: r.BankAccounts, Tx: r.Tx},
		DeleteBankAccount: bankaccount.DeleteBankAccount{
			Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, RecurringExpenses: r.RecurringExpenses, Tx: r.Tx,
		},

		CreateCard: card.CreateCard{Accounts: r.BankAccounts, Cards: r.Cards},
		ListCards:  card.ListCards{Accounts: r.BankAccounts, Cards: r.Cards},
		UpdateCard: card.UpdateCard{Cards: r.Cards, Tx: r.Tx},
		DeleteCard: card.DeleteCard{Cards: r.Cards},

		CreateExpense: expense.CreateExpense{Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, Tx: r.Tx},
		ListExpenses:  expense.ListExpenses{Expenses: r.Expenses},
		GetExpense:    expense.GetExpense{Expenses: r.Expenses},
		DeleteExpense: expense.DeleteExpense{Expenses: r.Expenses, Tx: r.Tx},

		CreateIncome:          income.CreateIncome{Incomes: r.Incomes},
		ListIncomes:           income.ListIncomes{Incomes: r.Incomes, Overrides: r.Overrides},
		GetIncome:             income.GetIncome{Incomes: r.Incomes},
		GetIncomeSeries:       income.GetIncomeSeries{Incomes: r.Incomes},
		UpdateIncome:          income.UpdateIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tx: r.Tx, Clock: s.Clock},
		StopIncome:            income.StopIncome{Incomes: r.Incomes, Tx: r.Tx},
		DeleteIncome:          income.DeleteIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tx: r.Tx},
		SetIncomeOccurrence:   income.SetIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},
		ClearIncomeOccurrence: income.ClearIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},

		CreateRecurringExpense: recurringexpense.CreateRecurringExpense{
			Accounts: r.BankAccounts, Cards: r.Cards, RecurringExpenses: r.RecurringExpenses,
		},
		ListRecurringExpenses:     recurringexpense.ListRecurringExpenses{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides},
		GetRecurringExpense:       recurringexpense.GetRecurringExpense{RecurringExpenses: r.RecurringExpenses},
		GetRecurringExpenseSeries: recurringexpense.GetRecurringExpenseSeries{RecurringExpenses: r.RecurringExpenses},
		UpdateRecurringExpense: recurringexpense.UpdateRecurringExpense{
			Accounts: r.BankAccounts, Cards: r.Cards, RecurringExpenses: r.RecurringExpenses,
			Overrides: r.Overrides, Tx: r.Tx, Clock: s.Clock,
		},
		StopRecurringExpense:            recurringexpense.StopRecurringExpense{RecurringExpenses: r.RecurringExpenses, Tx: r.Tx},
		DeleteRecurringExpense:          recurringexpense.DeleteRecurringExpense{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Tx: r.Tx},
		SetRecurringExpenseOccurrence:   recurringexpense.SetRecurringExpenseOccurrence{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides},
		ClearRecurringExpenseOccurrence: recurringexpense.ClearRecurringExpenseOccurrence{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides},

		UploadInvoice: invoiceimport.UploadInvoice{
			Accounts: r.BankAccounts, Imports: r.InvoiceImports, Files: s.Imports.Files, Queue: s.Imports.Queue,
			Hub: s.Imports.Hub, Clock: s.Clock, MaxBytes: s.Imports.MaxBytes,
			Process: invoiceimport.ProcessInvoiceImport{
				Imports: r.InvoiceImports, Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses,
				Recurring: r.RecurringExpenses, Overrides: r.Overrides,
				Parser: s.Imports.Parser, Files: s.Imports.Files, Hub: s.Imports.Hub,
			},
		},
		ListInvoiceImports: invoiceimport.ListInvoiceImports{Imports: r.InvoiceImports},
		GetInvoiceImport:   invoiceimport.GetInvoiceImport{Imports: r.InvoiceImports},
		WatchInvoiceImport: invoiceimport.WatchInvoiceImport{Imports: r.InvoiceImports, Hub: s.Imports.Hub},
		ConfirmInvoiceImport: invoiceimport.ConfirmInvoiceImport{
			Imports: r.InvoiceImports, Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses,
			Hub: s.Imports.Hub, Tx: r.Tx,
		},

		GetProjection: projection.GetProjection{
			Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
			RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Clock: s.Clock,
		},
		GetProjectionMonth: projection.GetProjectionMonth{
			Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
			RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Clock: s.Clock,
		},

		Tokens: s.Tokens,
	}
}
