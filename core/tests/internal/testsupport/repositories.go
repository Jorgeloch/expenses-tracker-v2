package testsupport

import v1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"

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
	Tx                NoTx
}

// NewRepositories returns empty fakes.
func NewRepositories() *Repositories {
	return &Repositories{
		Users:             NewInMemoryUsers(),
		BankAccounts:      &InMemoryBankAccounts{},
		Cards:             &InMemoryCards{},
		Expenses:          &InMemoryExpenses{},
		Incomes:           &InMemoryIncomes{},
		RecurringExpenses: &InMemoryRecurringExpenses{},
		Overrides:         &InMemoryOverrides{},
		InvoiceImports:    &InMemoryInvoiceImports{},
	}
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
		Tx:                r.Tx,
	}
}
