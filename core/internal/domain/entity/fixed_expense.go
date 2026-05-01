package entity

import (
	"fmt"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type FixedExpense struct {
	ID          valueobject.ID
	Description string
	DayOfMonth  uint8
	Amount      valueobject.Money
}

func CreateFixedExpense(id valueobject.ID, description string, dayOfMonth uint8, amount valueobject.Money) (FixedExpense, error) {
	if dayOfMonth < 1 || dayOfMonth > 31 {
		return FixedExpense{}, fmt.Errorf("A valid day of month must be provided")
	}

	if strings.TrimSpace(description) == "" {
		return FixedExpense{}, fmt.Errorf("description should be provided")
	}

	if id == (valueobject.ID{}) {
		var err error

		id, err = valueobject.GenerateID()
		if err != nil {
			return FixedExpense{}, err
		}
	}

	return FixedExpense{
		ID:          id,
		Description: description,
		DayOfMonth:  dayOfMonth,
		Amount:      amount,
	}, nil
}
