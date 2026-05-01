package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type Expense struct {
	ID                valueobject.ID
	Description       string
	TotalAmount       valueobject.Money
	Type              valueobject.ExpenseType
	CardID            valueobject.ID
	NumOfInstallments uint8
	CreatedAt         time.Time
}

func createExpense(
	id valueobject.ID,
	description string,
	totalAmount valueobject.Money,
	expenseType valueobject.ExpenseType,
	cardID valueobject.ID,
	numOfInstallments uint8,
	createdAt time.Time,
) Expense {
	return Expense{
		ID:                id,
		Description:       description,
		TotalAmount:       totalAmount,
		Type:              expenseType,
		CardID:            cardID,
		NumOfInstallments: numOfInstallments,
		CreatedAt:         createdAt,
	}
}

func CreateCreditExpense(
	id valueobject.ID,
	description string,
	totalAmount valueobject.Money,
	cardID valueobject.ID,
	numOfInstallments uint8,
	createdAt time.Time,
) (Expense, error) {
	if id == (valueobject.ID{}) {
		var err error
		id, err = valueobject.GenerateID()
		if err != nil {
			return Expense{}, err
		}
	}

	if strings.TrimSpace(description) == "" {
		return Expense{}, fmt.Errorf("description should be provided")
	}

	if totalAmount == (valueobject.Money{}) {
		return Expense{}, fmt.Errorf("total amount should be provided")
	}

	if cardID == (valueobject.ID{}) {
		return Expense{}, fmt.Errorf("card must be provided in credit expenses")
	}

	if numOfInstallments < 1 {
		return Expense{}, fmt.Errorf("number of installments must be at least 1")
	}

	if createdAt.IsZero() {
		return Expense{}, fmt.Errorf("date of creation must be provided")
	}

	return createExpense(
		id,
		description,
		totalAmount,
		valueobject.CREDIT,
		cardID,
		numOfInstallments,
		createdAt,
	), nil
}

func CreateCashExpense(
	id valueobject.ID,
	description string,
	totalAmount valueobject.Money,
	createdAt time.Time,
) (Expense, error) {
	if totalAmount == (valueobject.Money{}) {
		return Expense{}, fmt.Errorf("total amount should be provided")
	}

	if createdAt.IsZero() {
		return Expense{}, fmt.Errorf("date of creation must be provided")
	}

	if strings.TrimSpace(description) == "" {
		return Expense{}, fmt.Errorf("description should be provided")
	}

	if id == (valueobject.ID{}) {
		var err error
		id, err = valueobject.GenerateID()
		if err != nil {
			return Expense{}, err
		}
	}

	return createExpense(
		id,
		description,
		totalAmount,
		valueobject.CASH,
		valueobject.ID{},
		0,
		createdAt,
	), nil
}
