package projection

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// MaxMonthsAhead is how far past the current month the projection goes. Incomes don't
// model raises and nothing models investments, so farther months would mean little.
const MaxMonthsAhead = 11

// loader reads everything the projection needs.
type loader struct {
	Accounts          repository.IBankAccountRepository
	Expenses          repository.IExpenseRepository
	Incomes           repository.IIncomeRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
}

// items loads the user's whole history up to the end of `until` and turns it into
// projection items. The balance of any month depends on everything before it, so nothing
// earlier can be left out; a few years of records are a few thousand rows.
func (l loader) items(ctx context.Context, userID valueobject.ID, until valueobject.YearMonth) ([]service.ProjectionItem, []entity.BankAccount, error) {
	end := until.AddMonths(1).FirstDay().AddDate(0, 0, -1)
	var (
		data service.ProjectionData
		err  error
	)
	accounts, err := l.Accounts.ListByUser(ctx, userID, repository.All)
	if err != nil {
		return nil, nil, err
	}
	expenses, err := l.Expenses.ListByUser(ctx, userID, repository.ExpenseFilter{To: &end}, repository.All)
	if err != nil {
		return nil, nil, err
	}
	data.Accounts, data.Expenses = accounts.Items, expenses.Items
	if data.Incomes, err = l.Incomes.ListInRange(ctx, userID, time.Time{}, end); err != nil {
		return nil, nil, err
	}
	if data.RecurringExpenses, err = l.RecurringExpenses.ListInRange(ctx, userID, time.Time{}, end); err != nil {
		return nil, nil, err
	}

	var incomeIDs, expenseIDs []valueobject.ID
	for _, in := range data.Incomes {
		if in.IsRecurring {
			incomeIDs = append(incomeIDs, in.ID)
		}
	}
	for _, re := range data.RecurringExpenses {
		expenseIDs = append(expenseIDs, re.ID)
	}
	for kind, ids := range map[entity.OverrideParentKind][]valueobject.ID{
		entity.OverrideOfIncome: incomeIDs, entity.OverrideOfRecurringExpense: expenseIDs,
	} {
		if len(ids) == 0 {
			continue
		}
		overrides, err := l.Overrides.ListByParents(ctx, kind, ids)
		if err != nil {
			return nil, nil, err
		}
		data.Overrides = append(data.Overrides, overrides...)
	}
	return service.ProjectionItems(data, until), data.Accounts, nil
}

// bounds are the first and last months the user can see: the month of the first record
// (or the current month, when earlier or without records) and the current month plus
// MaxMonthsAhead.
func bounds(items []service.ProjectionItem, current valueobject.YearMonth) (first, last valueobject.YearMonth) {
	first = current
	if f, ok := service.FirstCompetence(items); ok && f.Before(current) {
		first = f
	}
	return first, current.AddMonths(MaxMonthsAhead)
}

func accountIDs(accounts []entity.BankAccount) []valueobject.ID {
	ids := make([]valueobject.ID, len(accounts))
	for i, a := range accounts {
		ids[i] = a.ID
	}
	return ids
}
