package repository

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type IInstallmentRepository interface {
	Save(entity.Installment) error
	BatchSave([]entity.Installment) error
	FindByID(id valueobject.ID) (entity.Installment, error)
	FindAll() ([]entity.Installment, error)
	Delete(id valueobject.ID) error
}
