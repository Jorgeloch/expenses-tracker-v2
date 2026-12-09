package card_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos  *ts.Repositories
	create card.CreateCard
	list   card.ListCards
	update card.UpdateCard
	delete card.DeleteCard
}

func newFixture() fixture {
	r := ts.NewRepositories()
	return fixture{
		repos:  r,
		create: card.CreateCard{Accounts: r.BankAccounts, Cards: r.Cards},
		list:   card.ListCards{Accounts: r.BankAccounts, Cards: r.Cards},
		update: card.UpdateCard{Cards: r.Cards, Tx: r.Tx},
		delete: card.DeleteCard{Cards: r.Cards, TagRules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},
	}
}

// account stores a bank account for the context's user and returns it.
func (f fixture) account(t *testing.T, ctx context.Context) entity.BankAccount {
	t.Helper()
	user, _ := actor.From(ctx)
	a, _ := entity.NewBankAccount(user, "nubank", "", 1, 9)
	_ = f.repos.BankAccounts.Create(ctx, a)
	return a
}

func (f fixture) mustCreate(t *testing.T, ctx context.Context, accountID, digits string) dto.CardDTO {
	t.Helper()
	c, err := f.create.Execute(ctx, dto.CreateCardRequestDTO{BankAccountID: accountID, LastDigits: digits})
	if err != nil {
		t.Fatalf("create card: %v", err)
	}
	return c
}
