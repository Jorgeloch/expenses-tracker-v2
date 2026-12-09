package service_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func newAccount(t *testing.T, closing, due int) entity.BankAccount {
	t.Helper()
	user, _ := valueobject.GenerateID()
	a, err := entity.NewBankAccount(user, "nubank", "", closing, due)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func ym(y int, m time.Month) valueobject.YearMonth { return valueobject.YearMonth{Year: y, Month: m} }

func cents(c int64) valueobject.Money { return valueobject.NewMoney(c) }

func line(bank string, d time.Time, c int64, description, card string, kind valueobject.ExpenseKind, k, n int) valueobject.InvoiceLine {
	l := valueobject.InvoiceLine{Bank: bank, Date: d, Amount: cents(c), Description: description, CardDigits: card, Kind: kind}
	if n > 1 {
		l.Installment = &valueobject.InstallmentRef{Number: k, Total: n}
	}
	return l
}
