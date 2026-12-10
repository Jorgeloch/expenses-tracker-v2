package bank

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank/dto"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListBanks returns the banks a user can open an account at.
type ListBanks struct {
	Banks repository.IBankRepository
}

// Execute lists a page of the banks, ordered by name.
func (uc ListBanks) Execute(ctx context.Context, in dto.ListBanksRequestDTO) (appdto.PageDTO[dto.BankDTO], error) {
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return appdto.PageDTO[dto.BankDTO]{}, err
	}
	banks, err := uc.Banks.List(ctx, page.Repository())
	if err != nil {
		return appdto.PageDTO[dto.BankDTO]{}, err
	}
	return application.MapPage(banks, page, func(b entity.Bank) dto.BankDTO {
		return dto.BankDTO{Code: b.Code, Name: b.Name}
	}), nil
}
