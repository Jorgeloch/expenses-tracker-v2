package entity

import (
	"fmt"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type Card struct {
	ID          valueobject.ID
	Description string
	ClosignDay  uint8
	DueDay      uint8
}

func NewCard(
	id valueobject.ID,
	description string,
	closingDay uint8,
	dueDay uint8,
) (Card, error) {
	if closingDay < 1 || closingDay > 30 {
		return Card{}, fmt.Errorf("card's closing day must be a valid day")
	}

	if dueDay < 1 || dueDay > 30 {
		return Card{}, fmt.Errorf("card's due day must be a valid day")
	}

	if strings.TrimSpace(description) == "" {
		return Card{}, fmt.Errorf("description should be provided")
	}

	if id == (valueobject.ID{}) {
		var err error

		id, err = valueobject.GenerateID()

		if err != nil {
			return Card{}, err
		}
	}

	return Card{
		ID:          id,
		Description: description,
		ClosignDay:  closingDay,
		DueDay:      dueDay,
	}, nil
}
