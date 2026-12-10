package history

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

// Loader reads the user's whole history.
type Loader struct {
	Accounts          repository.IBankAccountRepository
	Expenses          repository.IExpenseRepository
	Incomes           repository.IIncomeRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
}

// Load reads the user's records up to the end of `until`. The balance of any month depends
// on everything before it, so nothing earlier can be left out; a few years of records are a
// few thousand rows.
func (l Loader) Load(ctx context.Context, userID valueobject.ID, until valueobject.YearMonth) (service.ProjectionData, error) {
	end := until.AddMonths(1).FirstDay().AddDate(0, 0, -1)
	var (
		data service.ProjectionData
		err  error
	)
	accounts, err := l.Accounts.ListByUser(ctx, userID, repository.All)
	if err != nil {
		return data, err
	}
	expenses, err := l.Expenses.ListByUser(ctx, userID, repository.ExpenseFilter{To: &end}, repository.All)
	if err != nil {
		return data, err
	}
	data.Accounts, data.Expenses = accounts.Items, expenses.Items
	if data.Incomes, err = l.Incomes.ListInRange(ctx, userID, time.Time{}, end); err != nil {
		return data, err
	}
	if data.RecurringExpenses, err = l.RecurringExpenses.ListInRange(ctx, userID, time.Time{}, end); err != nil {
		return data, err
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
			return data, err
		}
		data.Overrides = append(data.Overrides, overrides...)
	}
	return data, nil
}
