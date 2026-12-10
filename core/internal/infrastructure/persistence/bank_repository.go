package persistence

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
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
func (r BankRepository) List(ctx context.Context) ([]entity.Bank, error) {
	var models []bankModel
	if err := conn(ctx, r.DB).Order("name").Find(&models).Error; err != nil {
		return nil, err
	}
	banks := make([]entity.Bank, len(models))
	for i, m := range models {
		banks[i] = entity.Bank{Code: m.Code, Name: m.Name}
	}
	return banks, nil
}

// FindByCode implements repository.IBankRepository.
func (r BankRepository) FindByCode(ctx context.Context, code string) (entity.Bank, error) {
	var m bankModel
	if err := conn(ctx, r.DB).First(&m, "code = ?", code).Error; err != nil {
		return entity.Bank{}, mapError(err, "bank", "bank already exists")
	}
	return entity.Bank{Code: m.Code, Name: m.Name}, nil
}
