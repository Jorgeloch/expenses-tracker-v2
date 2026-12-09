package persistence

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"gorm.io/gorm"
)

// bankModel maps the banks table (reference data seeded by a migration).
type bankModel struct {
	Code string `gorm:"primaryKey"`
	Name string
	AuditModel
}

func (bankModel) TableName() string { return "banks" }

// BankRepository implements repository.IBankRepository.
type BankRepository struct {
	DB *gorm.DB
}

// List implements repository.IBankRepository.
func (r BankRepository) List(ctx context.Context, page repository.Page) (repository.Paged[entity.Bank], error) {
	var models []bankModel
	total, err := findPage(conn(ctx, r.DB), "name, code", page, nil, &models)
	if err != nil {
		return repository.Paged[entity.Bank]{}, err
	}
	return mapPaged(models, total, func(m bankModel) entity.Bank {
		return entity.Bank{Code: m.Code, Name: m.Name}
	}), nil
}

// FindByCode implements repository.IBankRepository.
func (r BankRepository) FindByCode(ctx context.Context, code string) (entity.Bank, error) {
	var m bankModel
	if err := conn(ctx, r.DB).First(&m, "code = ?", code).Error; err != nil {
		return entity.Bank{}, mapError(err, "bank", "bank already exists")
	}
	return entity.Bank{Code: m.Code, Name: m.Name}, nil
}
