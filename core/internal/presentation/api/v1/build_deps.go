package v1

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/authsession"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/report"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule"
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
	Tags              repository.ITagRepository
	TagRules          repository.ITagRuleRepository
	TagAssignments    repository.ITagAssignmentRepository
	AccountData       repository.IAccountDataRepository
	RefreshTokens     repository.IRefreshTokenRepository
	Tx                application.TxManager
}

// TokenService issues and verifies access tokens.
type TokenService interface {
	application.TokenIssuer
	shared.TokenVerifier
}

// Limiters are the rate limiters of the auth routes (ADR 0034). A nil limiter means no limit.
type Limiters struct {
	// LoginIP, RegisterIP and RefreshIP count the attempts per client IP, on their route.
	LoginIP, RegisterIP, RefreshIP application.AttemptLimiter
	// LoginEmail counts the failed logins per email.
	LoginEmail application.AttemptLimiter
}

// Services are the other ports the use cases need.
type Services struct {
	Hasher application.PasswordHasher
	Tokens TokenService
	// RefreshTokens creates and hashes the opaque refresh tokens.
	RefreshTokens application.RefreshTokens
	// AccessTTL must equal the lifetime Tokens gives the access tokens; RefreshIdleTTL and
	// RefreshMaxTTL bound the refresh tokens (ADR 0031).
	AccessTTL, RefreshIdleTTL, RefreshMaxTTL time.Duration
	// DummyHash is compared on logins with an unknown email (see user.LoginUser).
	DummyHash string
	// Limiters throttle the auth routes; the zero value limits nothing.
	Limiters Limiters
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
	tagger := tagging.Tagger{Tags: r.Tags, Rules: r.TagRules, Assignments: r.TagAssignments}
	loader := history.Loader{
		Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
		RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides,
	}
	sessions := authsession.Issuer{
		Tokens: s.Tokens, Refresh: s.RefreshTokens, Repo: r.RefreshTokens, Clock: s.Clock,
		AccessTTL: s.AccessTTL, IdleTTL: s.RefreshIdleTTL, MaxTTL: s.RefreshMaxTTL,
	}
	return Deps{
		RegisterUser:    user.RegisterUser{Users: r.Users, Hasher: s.Hasher, Sessions: sessions, Tx: r.Tx},
		LoginUser:       user.LoginUser{Users: r.Users, Hasher: s.Hasher, Sessions: sessions, DummyHash: s.DummyHash, EmailAttempts: s.Limiters.LoginEmail},
		RefreshSession:  user.RefreshSession{Users: r.Users, Refresh: s.RefreshTokens, Tokens: r.RefreshTokens, Sessions: sessions, Tx: r.Tx, Clock: s.Clock},
		LogoutUser:      user.LogoutUser{Refresh: s.RefreshTokens, Tokens: r.RefreshTokens, Tx: r.Tx, Clock: s.Clock},
		GetMe:           user.GetMe{Users: r.Users},
		UpdateMe:        user.UpdateMe{Users: r.Users, Tx: r.Tx},
		DeleteMe:        user.DeleteMe{Users: r.Users, AccountData: r.AccountData, Tx: r.Tx},
		CheckActiveUser: user.CheckActiveUser{Users: r.Users},

		ListBanks: bank.ListBanks{Banks: r.Banks},

		CreateBankAccount: bankaccount.CreateBankAccount{Accounts: r.BankAccounts, Banks: r.Banks},
		ListBankAccounts:  bankaccount.ListBankAccounts{Accounts: r.BankAccounts},
		GetBankAccount:    bankaccount.GetBankAccount{Accounts: r.BankAccounts},
		UpdateBankAccount: bankaccount.UpdateBankAccount{Accounts: r.BankAccounts, Tx: r.Tx},
		DeleteBankAccount: bankaccount.DeleteBankAccount{
			Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, RecurringExpenses: r.RecurringExpenses, TagRules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx,
		},

		CreateCard: card.CreateCard{Accounts: r.BankAccounts, Cards: r.Cards},
		ListCards:  card.ListCards{Accounts: r.BankAccounts, Cards: r.Cards},
		UpdateCard: card.UpdateCard{Cards: r.Cards, Tx: r.Tx},
		DeleteCard: card.DeleteCard{Cards: r.Cards, TagRules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},

		CreateExpense:  expense.CreateExpense{Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		ListExpenses:   expense.ListExpenses{Expenses: r.Expenses, Tagger: tagger},
		GetExpense:     expense.GetExpense{Expenses: r.Expenses, Tagger: tagger},
		DeleteExpense:  expense.DeleteExpense{Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		SetExpenseTags: expense.SetExpenseTags{Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},

		CreateIncome:          income.CreateIncome{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		ListIncomes:           income.ListIncomes{Incomes: r.Incomes, Overrides: r.Overrides, Tagger: tagger},
		GetIncome:             income.GetIncome{Incomes: r.Incomes, Tagger: tagger},
		GetIncomeSeries:       income.GetIncomeSeries{Incomes: r.Incomes, Tagger: tagger},
		UpdateIncome:          income.UpdateIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tagger: tagger, Tx: r.Tx, Clock: s.Clock},
		StopIncome:            income.StopIncome{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		DeleteIncome:          income.DeleteIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tagger: tagger, Tx: r.Tx},
		SetIncomeTags:         income.SetIncomeTags{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		SetIncomeOccurrence:   income.SetIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},
		ClearIncomeOccurrence: income.ClearIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},

		CreateRecurringExpense: recurringexpense.CreateRecurringExpense{
			Accounts: r.BankAccounts, Cards: r.Cards, RecurringExpenses: r.RecurringExpenses, Tagger: tagger, Tx: r.Tx,
		},
		ListRecurringExpenses:     recurringexpense.ListRecurringExpenses{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Tagger: tagger},
		GetRecurringExpense:       recurringexpense.GetRecurringExpense{RecurringExpenses: r.RecurringExpenses, Tagger: tagger},
		GetRecurringExpenseSeries: recurringexpense.GetRecurringExpenseSeries{RecurringExpenses: r.RecurringExpenses, Tagger: tagger},
		UpdateRecurringExpense: recurringexpense.UpdateRecurringExpense{
			Accounts: r.BankAccounts, Cards: r.Cards, RecurringExpenses: r.RecurringExpenses,
			Overrides: r.Overrides, Tagger: tagger, Tx: r.Tx, Clock: s.Clock,
		},
		StopRecurringExpense:            recurringexpense.StopRecurringExpense{RecurringExpenses: r.RecurringExpenses, Tagger: tagger, Tx: r.Tx},
		DeleteRecurringExpense:          recurringexpense.DeleteRecurringExpense{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Tagger: tagger, Tx: r.Tx},
		SetRecurringExpenseTags:         recurringexpense.SetRecurringExpenseTags{RecurringExpenses: r.RecurringExpenses, Tagger: tagger, Tx: r.Tx},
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
		GetInvoiceImport:   invoiceimport.GetInvoiceImport{Imports: r.InvoiceImports, Tagger: tagger},
		WatchInvoiceImport: invoiceimport.WatchInvoiceImport{Imports: r.InvoiceImports, Hub: s.Imports.Hub},
		ConfirmInvoiceImport: invoiceimport.ConfirmInvoiceImport{
			Imports: r.InvoiceImports, Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses,
			Tagger: tagger, Hub: s.Imports.Hub, Tx: r.Tx,
		},

		CreateTag: tag.CreateTag{Tags: r.Tags},
		ListTags:  tag.ListTags{Tags: r.Tags},
		GetTag:    tag.GetTag{Tags: r.Tags},
		UpdateTag: tag.UpdateTag{Tags: r.Tags, Rules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},
		DeleteTag: tag.DeleteTag{Tags: r.Tags, Rules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},

		CreateTagRule: tagrule.CreateTagRule{Accounts: r.BankAccounts, Cards: r.Cards, Tags: r.Tags, Rules: r.TagRules},
		ListTagRules:  tagrule.ListTagRules{Rules: r.TagRules},
		GetTagRule:    tagrule.GetTagRule{Rules: r.TagRules},
		UpdateTagRule: tagrule.UpdateTagRule{Accounts: r.BankAccounts, Cards: r.Cards, Tags: r.Tags, Rules: r.TagRules, Tx: r.Tx},
		DeleteTagRule: tagrule.DeleteTagRule{Rules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},
		ApplyTagRules: tagrule.ApplyTagRules{
			Expenses: r.Expenses, Incomes: r.Incomes, RecurringExpenses: r.RecurringExpenses,
			Rules: r.TagRules, Tagger: tagger, Tx: r.Tx,
		},

		GetProjection: projection.GetProjection{
			Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
			RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Clock: s.Clock,
		},
		GetProjectionMonth: projection.GetProjectionMonth{
			Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
			RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Clock: s.Clock,
		},

		ListReceivables:     receivable.ListReceivables{Tags: r.Tags, Assignments: r.TagAssignments, History: loader, Clock: s.Clock},
		ListReceivableLines: receivable.ListReceivableLines{Tags: r.Tags, Assignments: r.TagAssignments, History: loader, Clock: s.Clock},
		GetTagReport:        report.GetTagReport{Tags: r.Tags, Assignments: r.TagAssignments, History: loader, Clock: s.Clock},

		LoginIPLimiter:    s.Limiters.LoginIP,
		RegisterIPLimiter: s.Limiters.RegisterIP,
		RefreshIPLimiter:  s.Limiters.RefreshIP,

		Tokens: s.Tokens,
	}
}
