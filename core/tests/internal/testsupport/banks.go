package testsupport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// InMemoryBanks implements repository.IBankRepository with the same banks the migration
// seeds.
type InMemoryBanks struct{}

var seededBanks = []entity.Bank{{Code: "inter", Name: "Inter"}, {Code: "nubank", Name: "Nubank"}}

// List implements repository.IBankRepository.
func (InMemoryBanks) List(_ context.Context, page repository.Page) (repository.Paged[entity.Bank], error) {
	return pageOf(append([]entity.Bank(nil), seededBanks...), page), nil
}

// FindByCode implements repository.IBankRepository.
func (InMemoryBanks) FindByCode(_ context.Context, code string) (entity.Bank, error) {
	for _, b := range seededBanks {
		if b.Code == code {
			return b, nil
		}
	}
	return entity.Bank{}, notFound("bank")
}
