package valueobject

import (
	"fmt"

	"github.com/google/uuid"
)

type ID struct {
	Value uuid.UUID
}

func GenerateID() (ID, error) {
	id, err := uuid.NewUUID()

	if err != nil {
		return ID{}, fmt.Errorf("Error trying to generate ID: %v", err)
	}

	return ID{
		Value: id,
	}, nil
}

func FromString(value string) (ID, error) {
	if err := uuid.Validate(value); err != nil {
		return ID{}, fmt.Errorf("Error trying to parse id: %v", err)
	}

	parsed, err := uuid.FromBytes([]byte(value))
	if err != nil {
		return ID{}, fmt.Errorf("Error trying to convert string to id: %v", err)
	}

	return ID{
		Value: parsed,
	}, nil
}
