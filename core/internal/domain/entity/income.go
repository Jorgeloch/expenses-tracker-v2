package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type Income struct {
	ID          valueobject.ID
	Description string
	Amount      valueobject.Money
	Date        time.Time
}

func CreateIncome(
	id valueobject.ID,
	description string,
	amount valueobject.Money,
	date time.Time,
) (Income, error) {
	if strings.TrimSpace(description) == "" {
		return Income{}, fmt.Errorf("a valid description must be provided")
	}

	if id == (valueobject.ID{}) {
		var err error

		id, err = valueobject.GenerateID()
		if err != nil {
			return Income{}, err
		}
	}

	return Income{
		ID:          id,
		Description: description,
		Amount:      amount,
		Date:        date,
	}, nil
}
