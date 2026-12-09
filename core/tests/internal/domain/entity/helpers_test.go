package entity_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func newID(t *testing.T) valueobject.ID {
	t.Helper()
	id, err := valueobject.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func money(t *testing.T, s string) valueobject.Money {
	t.Helper()
	m, err := valueobject.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func newAccount(t *testing.T, closing, due int) entity.BankAccount {
	t.Helper()
	a, err := entity.NewBankAccount(newID(t), "nubank", "", closing, due)
	if err != nil {
		t.Fatalf("NewBankAccount: %v", err)
	}
	return a
}

func newCard(t *testing.T, a entity.BankAccount, digits string) entity.Card {
	t.Helper()
	c, err := entity.NewCard(a, digits, "")
	if err != nil {
		t.Fatalf("NewCard: %v", err)
	}
	return c
}

func monthly(t *testing.T, start time.Time) valueobject.Recurrence {
	t.Helper()
	r, err := valueobject.NewRecurrence(valueobject.Monthly, 1, start, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
