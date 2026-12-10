package testsupport

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	v1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"
)

// Repositories bundles one fake of every repository, sharing state the way one database
// would.
type Repositories struct {
	Users             *InMemoryUsers
	Banks             InMemoryBanks
	BankAccounts      *InMemoryBankAccounts
	Cards             *InMemoryCards
	Expenses          *InMemoryExpenses
	Incomes           *InMemoryIncomes
	RecurringExpenses *InMemoryRecurringExpenses
	Overrides         *InMemoryOverrides
	InvoiceImports    *InMemoryInvoiceImports
	Tags              *InMemoryTags
	TagRules          *InMemoryTagRules
	TagAssignments    *InMemoryTagAssignments
	AccountData       *InMemoryAccountData
	RefreshTokens     *InMemoryRefreshTokens
	Tx                NoTx
}

// NewRepositories returns empty fakes.
func NewRepositories() *Repositories {
	assignments := &InMemoryTagAssignments{}
	r := &Repositories{
		Users:             NewInMemoryUsers(),
		BankAccounts:      &InMemoryBankAccounts{},
		Cards:             &InMemoryCards{},
		Expenses:          &InMemoryExpenses{Tags: assignments},
		Incomes:           &InMemoryIncomes{},
		RecurringExpenses: &InMemoryRecurringExpenses{},
		Overrides:         &InMemoryOverrides{},
		InvoiceImports:    &InMemoryInvoiceImports{},
		Tags:              &InMemoryTags{},
		TagRules:          &InMemoryTagRules{},
		TagAssignments:    assignments,
		RefreshTokens:     &InMemoryRefreshTokens{},
	}
	r.AccountData = &InMemoryAccountData{Repos: r, Users: r.Users}
	return r
}

// V1 returns the fakes as the v1 dependency set.
func (r *Repositories) V1() v1.Repositories {
	return v1.Repositories{
		Users:             r.Users,
		Banks:             r.Banks,
		BankAccounts:      r.BankAccounts,
		Cards:             r.Cards,
		Expenses:          r.Expenses,
		Incomes:           r.Incomes,
		RecurringExpenses: r.RecurringExpenses,
		Overrides:         r.Overrides,
		InvoiceImports:    r.InvoiceImports,
		Tags:              r.Tags,
		TagRules:          r.TagRules,
		TagAssignments:    r.TagAssignments,
		AccountData:       r.AccountData,
		RefreshTokens:     r.RefreshTokens,
		Tx:                r.Tx,
	}
}

// NewTagger builds the tagging service on top of the fakes, the way BuildDeps does.
func NewTagger(r *Repositories) tagging.Tagger {
	return tagging.Tagger{Tags: r.Tags, Rules: r.TagRules, Assignments: r.TagAssignments}
}

// NewHistory builds the history loader on top of the fakes, the way BuildDeps does.
func NewHistory(r *Repositories) history.Loader {
	return history.Loader{
		Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
		RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides,
	}
}
