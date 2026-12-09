package bank

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListBanks returns the banks a user can open an account at.
type ListBanks struct {
	Banks repository.IBankRepository
}

// Execute lists every bank, ordered by name.
func (uc ListBanks) Execute(ctx context.Context) ([]dto.BankDTO, error) {
	banks, err := uc.Banks.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.BankDTO, len(banks))
	for i, b := range banks {
		out[i] = dto.BankDTO{Code: b.Code, Name: b.Name}
	}
	return out, nil
}
