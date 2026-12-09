package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

// IBankRepository reads the fixed list of supported banks.
type IBankRepository interface {
	// List returns every bank, ordered by name.
	List(ctx context.Context) ([]entity.Bank, error)
	// FindByCode returns domainerr.ErrNotFound for an unknown code.
	FindByCode(ctx context.Context, code string) (entity.Bank, error)
}
