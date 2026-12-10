package tagging_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestItemsDescribeTheirEntities(t *testing.T) {
	user, _ := valueobject.GenerateID()
	date := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	account, _ := entity.NewBankAccount(user, "nubank", "", 1, 9)
	card, _ := entity.NewCard(account, "9420", "")
	amount := valueobject.NewMoney(5000)

	e, err := entity.NewCreditExpense(account, &card, entity.ExpenseDetails{Description: "Uber", Amount: amount, Date: date}, 1)
	if err != nil {
		t.Fatal(err)
	}
	item := tagging.ExpenseItem(e)
	s := item.Subject
	if item.ID != e.ID || item.Amount != amount || item.Kind() != valueobject.TaggedExpense || s.Description != "Uber" ||
		s.BankAccountID == nil || *s.BankAccountID != account.ID || s.CardID == nil || *s.CardID != card.ID {
		t.Errorf("expense item = %+v", item)
	}

	rule, _ := valueobject.NewRecurrence(valueobject.Monthly, 1, date, nil)
	in, err := entity.NewRecurringIncome(user, "Salary", amount, rule)
	if err != nil {
		t.Fatal(err)
	}
	item = tagging.IncomeItem(in)
	if item.ID != in.SeriesID || item.Amount != amount || item.Kind() != valueobject.TaggedIncome || item.Subject.Description != "Salary" {
		t.Errorf("income item = %+v", item)
	}

	re, err := entity.NewRecurringExpense(user, "Rent", amount, rule, entity.RecurringExpenseCharge{Account: &account, Card: &card})
	if err != nil {
		t.Fatal(err)
	}
	item = tagging.RecurringExpenseItem(re)
	s = item.Subject
	if item.ID != re.SeriesID || item.Amount != amount || item.Kind() != valueobject.TaggedRecurringExpense || s.Description != "Rent" ||
		s.BankAccountID == nil || *s.BankAccountID != account.ID || s.CardID == nil || *s.CardID != card.ID {
		t.Errorf("recurring expense item = %+v", item)
	}

	ids := tagging.IDs([]tagging.Item{tagging.ExpenseItem(e), item})
	if len(ids) != 2 || ids[0] != e.ID || ids[1] != re.SeriesID {
		t.Errorf("IDs = %v", ids)
	}
}
