package tagrule

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ApplyTagRules runs the enabled rules on the user's existing items: expenses dated in the
// range and the income and recurring expense series with a segment active in it. It adds
// the rule tags that are missing, updates changed shares and removes rule tags no rule
// gives any more; manual tags and tags the user removed are left alone. All in one
// transaction.
type ApplyTagRules struct {
	Expenses          repository.IExpenseRepository
	Incomes           repository.IIncomeRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Rules             repository.ITagRuleRepository
	Tagger            tagging.Tagger
	Tx                application.TxManager
}

// The widest range a date can express, used for the open end of an unbounded apply.
var (
	earliest = time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	latest   = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)
)

// Execute applies the rules and counts what changed.
func (uc ApplyTagRules) Execute(ctx context.Context, in dto.ApplyTagRulesRequestDTO) (dto.ApplyTagRulesResponseDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.ApplyTagRulesResponseDTO{}, err
	}
	from, to, err := parseBounds(in)
	if err != nil {
		return dto.ApplyTagRulesResponseDTO{}, err
	}

	var total tagging.RefreshCounts
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		rules, err := uc.Rules.ListEnabled(ctx, userID)
		if err != nil {
			return err
		}
		for _, load := range []func(context.Context, valueobject.ID, time.Time, time.Time) ([]tagging.Item, error){
			uc.expenseItems, uc.incomeItems, uc.recurringExpenseItems,
		} {
			items, err := load(ctx, userID, from, to)
			if err != nil {
				return err
			}
			counts, err := uc.Tagger.RefreshWith(ctx, userID, items, rules)
			if err != nil {
				return err
			}
			total.Added += counts.Added
			total.Updated += counts.Updated
			total.Removed += counts.Removed
		}
		return nil
	})
	if err != nil {
		return dto.ApplyTagRulesResponseDTO{}, err
	}
	return dto.ApplyTagRulesResponseDTO{Added: total.Added, Updated: total.Updated, Removed: total.Removed}, nil
}

func parseBounds(in dto.ApplyTagRulesRequestDTO) (time.Time, time.Time, error) {
	from, to := earliest, latest
	if in.From != nil {
		d, err := valueobject.ParseDate(*in.From)
		if err != nil {
			return from, to, err
		}
		from = d
	}
	if in.To != nil {
		d, err := valueobject.ParseDate(*in.To)
		if err != nil {
			return from, to, err
		}
		to = d
	}
	if to.Before(from) {
		return from, to, domainerr.Validation("to must not be before from")
	}
	return from, to, nil
}

func (uc ApplyTagRules) expenseItems(ctx context.Context, userID valueobject.ID, from, to time.Time) ([]tagging.Item, error) {
	page, err := uc.Expenses.ListByUser(ctx, userID, repository.ExpenseFilter{From: &from, To: &to}, repository.All)
	if err != nil {
		return nil, err
	}
	items := make([]tagging.Item, len(page.Items))
	for i, e := range page.Items {
		items[i] = tagging.ExpenseItem(e.Expense)
	}
	return items, nil
}

// incomeItems describes each series by its latest segment.
func (uc ApplyTagRules) incomeItems(ctx context.Context, userID valueobject.ID, from, to time.Time) ([]tagging.Item, error) {
	segments, err := uc.Incomes.ListInRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	var items []tagging.Item
	seen := map[valueobject.ID]bool{}
	for _, s := range segments {
		if seen[s.SeriesID] {
			continue
		}
		seen[s.SeriesID] = true
		series, err := uc.Incomes.ListBySeries(ctx, userID, s.SeriesID)
		if err != nil {
			return nil, err
		}
		if len(series) > 0 {
			items = append(items, tagging.IncomeItem(series[len(series)-1]))
		}
	}
	return items, nil
}

// recurringExpenseItems describes each series by its latest segment.
func (uc ApplyTagRules) recurringExpenseItems(ctx context.Context, userID valueobject.ID, from, to time.Time) ([]tagging.Item, error) {
	segments, err := uc.RecurringExpenses.ListInRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	var items []tagging.Item
	seen := map[valueobject.ID]bool{}
	for _, s := range segments {
		if seen[s.SeriesID] {
			continue
		}
		seen[s.SeriesID] = true
		series, err := uc.RecurringExpenses.ListBySeries(ctx, userID, s.SeriesID)
		if err != nil {
			return nil, err
		}
		if len(series) > 0 {
			items = append(items, tagging.RecurringExpenseItem(series[len(series)-1]))
		}
	}
	return items, nil
}
