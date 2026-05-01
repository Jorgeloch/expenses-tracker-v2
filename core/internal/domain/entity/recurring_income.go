package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type RecurringIncome struct {
	ID          valueobject.ID
	Description string
	Amount      valueobject.Money
	DayOfMonth  uint8
	IsRecurring bool
	CreatedAt   time.Time
	StoppedAt   time.Time
}

func createRecurringIncome(
	id valueobject.ID,
	description string,
	amount valueobject.Money,
	dayOfMonth uint8,
	isRecurring bool,
	createdAt time.Time,
	stoppedAt time.Time,
) RecurringIncome {
	return RecurringIncome{
		ID:          id,
		Description: description,
		Amount:      amount,
		DayOfMonth:  dayOfMonth,
		IsRecurring: isRecurring,
		CreatedAt:   createdAt,
		StoppedAt:   stoppedAt,
	}
}

func CreateNewRecurringIncome(
	description string,
	amount valueobject.Money,
	dayOfMonth uint8,
) (RecurringIncome, error) {
	if strings.TrimSpace(description) == "" {
		return RecurringIncome{}, fmt.Errorf("A valid description must be provided")
	}

	id, err := valueobject.GenerateID()
	if err != nil {
		return RecurringIncome{}, err
	}

	return createRecurringIncome(
		id,
		description,
		amount,
		dayOfMonth,
		true,
		time.Now(),
		time.Time{},
	), nil
}

func ConstructRecurringIncome(
	id valueobject.ID,
	description string,
	amount valueobject.Money,
	dayOfMonth uint8,
	isRecurring bool,
	createdAt time.Time,
	stoppedAt time.Time,
) (RecurringIncome, error) {
	if id == (valueobject.ID{}) {
		return RecurringIncome{}, fmt.Errorf("A valid ID must be provided")
	}
	if strings.TrimSpace(description) == "" {
		return RecurringIncome{}, fmt.Errorf("A valid description must be provided")
	}
	if amount == (valueobject.Money{}) {
		return RecurringIncome{}, fmt.Errorf("A valid amount must be provided")
	}
	if dayOfMonth < 1 || dayOfMonth > 31 {
		return RecurringIncome{}, fmt.Errorf("A valid day of month must be provided")
	}
	if createdAt.IsZero() {
		return RecurringIncome{}, fmt.Errorf("A valid creation date must be provided")
	}

	return createRecurringIncome(
		id,
		description,
		amount,
		dayOfMonth,
		isRecurring,
		createdAt,
		stoppedAt,
	), nil
}
