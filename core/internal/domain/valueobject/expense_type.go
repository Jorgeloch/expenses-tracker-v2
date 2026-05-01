package valueobject

import "fmt"

type ExpenseType string

const (
	CREDIT ExpenseType = "CREDIT"
	CASH   ExpenseType = "CASH"
)

func NewExpenseType(value string) (ExpenseType, error) {
	et := ExpenseType(value)

	if !et.IsValid() {
		return "", fmt.Errorf("invalid expenseType: %s", value)
	}

	return et, nil
}

func (et ExpenseType) IsValid() bool {
	switch et {
	case CREDIT, CASH:
		return true
	default:
		return false
	}
}
