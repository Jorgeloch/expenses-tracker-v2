package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

// IBankRepository reads the supported banks (reference data seeded by migrations).
type IBankRepository interface {
	// List returns a page of the banks, ordered by name.
	List(ctx context.Context, page Page) (Paged[entity.Bank], error)
	// FindByCode returns domainerr.ErrNotFound for an unknown code.
	FindByCode(ctx context.Context, code string) (entity.Bank, error)
}
