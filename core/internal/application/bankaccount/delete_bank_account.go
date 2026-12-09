package bankaccount

import (
	"context"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// DeleteBankAccount soft-deletes an account, its cards and the tag rules that have a
// condition on them.
//
// An account that still has expenses or recurring expenses can't be deleted (409): delete
// or move them first, so no expense points to a deleted bill.
type DeleteBankAccount struct {
	Accounts          repository.IBankAccountRepository
	Cards             repository.ICardRepository
	Expenses          repository.IExpenseRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	TagRules          repository.ITagRuleRepository
	Assignments       repository.ITagAssignmentRepository
	Tx                application.TxManager
}

// Execute deletes the account and its cards in one transaction.
func (uc DeleteBankAccount) Execute(ctx context.Context, id string) error {
	userID, err := actor.Require(ctx)
	if err != nil {
		return err
	}
	accountID, err := application.ParseResourceID(id, "bank account")
	if err != nil {
		return err
	}

	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := uc.Accounts.FindByID(ctx, userID, accountID); err != nil {
			return err
		}
		expenses, err := uc.Expenses.CountByBankAccount(ctx, userID, accountID)
		if err != nil {
			return err
		}
		recurring, err := uc.RecurringExpenses.CountByBankAccount(ctx, userID, accountID)
		if err != nil {
			return err
		}
		if expenses+recurring > 0 {
			return fmt.Errorf("%w: the bank account has %d expenses and %d recurring expenses; delete them first",
				domainerr.ErrConflict, expenses, recurring)
		}
		if err := uc.Cards.SoftDeleteByBankAccount(ctx, userID, accountID); err != nil {
			return err
		}
		// The tag rules with a condition on the account or its cards go too; the tags they
		// gave stay on their items as manual tags.
		ruleIDs, err := uc.TagRules.DeleteByBankAccount(ctx, userID, accountID)
		if err != nil {
			return err
		}
		if _, err := uc.Assignments.DetachRules(ctx, userID, ruleIDs); err != nil {
			return err
		}
		return uc.Accounts.SoftDelete(ctx, userID, accountID)
	})
}
