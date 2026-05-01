package entity

import (
	"fmt"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type Installment struct {
	ID        valueobject.ID
	ExpenseID valueobject.ID
	Amount    uint64

	InstallmentNumber uint64
	TotalInstallments uint64

	DueDate    time.Time
	Competence valueobject.YearMonth
}

func newInstallment(
	id valueobject.ID,
	expenseID valueobject.ID,
	amount uint64,
	installmentNumber uint64,
	totalInstallments uint64,
	dueDate time.Time,
	competence valueobject.YearMonth,
) Installment {
	return Installment{
		ID:                id,
		ExpenseID:         expenseID,
		Amount:            amount,
		InstallmentNumber: installmentNumber,
		TotalInstallments: totalInstallments,
		DueDate:           dueDate,
		Competence:        competence,
	}
}

func CreateInstallment(
	expenseID valueobject.ID,
	amount uint64,
	installmentNumber uint64,
	totalInstallments uint64,
	dueDate time.Time,
	competence valueobject.YearMonth,
) (Installment, error) {
	if expenseID == (valueobject.ID{}) {
		return Installment{}, fmt.Errorf("expenseID is required")
	}
	if totalInstallments == 0 {
		return Installment{}, fmt.Errorf("totalInstallments must be greater than 0")
	}
	if totalInstallments < installmentNumber {
		return Installment{}, fmt.Errorf("totalInstallments must be greater than or equal to installmentNumber")
	}

	id, err := valueobject.GenerateID()
	if err != nil {
		return Installment{}, err
	}

	return newInstallment(id, expenseID, amount, installmentNumber, totalInstallments, dueDate, competence), nil
}
