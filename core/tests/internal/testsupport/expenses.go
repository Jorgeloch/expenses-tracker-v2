package testsupport

import (
	"context"
	"slices"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryExpenses implements repository.IExpenseRepository; each row holds the expense
// with its installments.
type InMemoryExpenses struct {
	Table[repository.ExpenseWithInstallments]
	// Tags answers the tag filter; NewRepositories shares it with the assignments fake.
	Tags *InMemoryTagAssignments
}

func ownedExpense(userID, id valueobject.ID) func(repository.ExpenseWithInstallments) bool {
	return func(e repository.ExpenseWithInstallments) bool {
		return e.Expense.ID == id && e.Expense.UserID == userID
	}
}

// Create implements repository.IExpenseRepository.
func (r *InMemoryExpenses) Create(ctx context.Context, e entity.Expense, installments []entity.Installment) error {
	r.insert(ctx, repository.ExpenseWithInstallments{Expense: e, Installments: installments})
	return nil
}

// FindByID implements repository.IExpenseRepository.
func (r *InMemoryExpenses) FindByID(_ context.Context, userID, id valueobject.ID) (repository.ExpenseWithInstallments, error) {
	if e, ok := r.first(ownedExpense(userID, id)); ok {
		return e, nil
	}
	return repository.ExpenseWithInstallments{}, notFound("expense")
}

// ListByUser implements repository.IExpenseRepository.
func (r *InMemoryExpenses) ListByUser(ctx context.Context, userID valueobject.ID, f repository.ExpenseFilter, page repository.Page) (repository.Paged[repository.ExpenseWithInstallments], error) {
	var tagged []valueobject.ID
	if f.Tags != nil && r.Tags != nil {
		tagged, _ = r.Tags.ItemsWithTags(ctx, userID, valueobject.TaggedExpense, *f.Tags)
	}
	out := r.live(func(e repository.ExpenseWithInstallments) bool {
		x := e.Expense
		return x.UserID == userID &&
			(f.From == nil || !x.Date.Before(*f.From)) &&
			(f.To == nil || !x.Date.After(*f.To)) &&
			(f.BankAccountID == nil || (x.BankAccountID != nil && *x.BankAccountID == *f.BankAccountID)) &&
			(f.Tags == nil || slices.Contains(tagged, x.ID))
	})
	slices.SortStableFunc(out, func(a, b repository.ExpenseWithInstallments) int { return b.Expense.Date.Compare(a.Expense.Date) })
	return pageOf(out, page), nil
}

// SoftDelete implements repository.IExpenseRepository.
func (r *InMemoryExpenses) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	return found(r.softDelete(ctx, ownedExpense(userID, id)), "expense")
}

// ListByBills implements repository.IExpenseRepository.
func (r *InMemoryExpenses) ListByBills(_ context.Context, userID, accountID valueobject.ID, from, to valueobject.YearMonth) ([]repository.ExpenseWithInstallments, error) {
	return r.live(func(e repository.ExpenseWithInstallments) bool {
		x := e.Expense
		if x.UserID != userID || x.BankAccountID == nil || *x.BankAccountID != accountID {
			return false
		}
		return slices.ContainsFunc(e.Installments, func(in entity.Installment) bool {
			return !in.Competence.Before(from) && !in.Competence.After(to)
		})
	}), nil
}

// CountByBankAccount implements repository.IExpenseRepository.
func (r *InMemoryExpenses) CountByBankAccount(_ context.Context, userID, accountID valueobject.ID) (int64, error) {
	return int64(len(r.live(func(e repository.ExpenseWithInstallments) bool {
		return e.Expense.UserID == userID && e.Expense.BankAccountID != nil && *e.Expense.BankAccountID == accountID
	}))), nil
}
