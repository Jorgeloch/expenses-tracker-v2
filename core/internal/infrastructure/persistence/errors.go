package persistence

import (
	"errors"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// mapError turns GORM errors into domain errors: no rows → ErrNotFound, unique violation
// → ErrConflict (with conflictMessage), foreign key violation → ErrValidation.
func mapError(err error, resource, conflictMessage string) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return notFound(resource)
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return fmt.Errorf("%w: %s", domainerr.ErrConflict, conflictMessage)
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return domainerr.Validation("%s refers to data that doesn't exist", resource)
	default:
		return err
	}
}

func notFound(resource string) error {
	return fmt.Errorf("%w: %s", domainerr.ErrNotFound, resource)
}

// expectOne turns "no row changed" into ErrNotFound for updates and deletes of one row.
func expectOne(rows int64, err error, resource string) error {
	if err != nil {
		return mapError(err, resource, resource+" already exists")
	}
	if rows == 0 {
		return notFound(resource)
	}
	return nil
}

func uuidPtr(id *valueobject.ID) *uuidValue {
	if id == nil {
		return nil
	}
	v := id.Value
	return &v
}

func idPtr(u *uuidValue) *valueobject.ID {
	if u == nil {
		return nil
	}
	id := valueobject.IDFromUUID(*u)
	return &id
}

func uuids(ids []valueobject.ID) []uuidValue {
	out := make([]uuidValue, len(ids))
	for i, id := range ids {
		out[i] = id.Value
	}
	return out
}
