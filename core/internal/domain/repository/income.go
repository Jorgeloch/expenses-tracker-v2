package repository

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type IIncomeRepository interface {
	Save(entity.Income) error
	FindByID(id valueobject.ID) (entity.Income, error)
	FindAll() ([]entity.Income, error)
	Delete(id valueobject.ID) error
}
