package repository

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type IFixedExpenseRepository interface {
	Save(entity.FixedExpense) error
	FindByID(id valueobject.ID) (entity.FixedExpense, error)
	FindAll() ([]entity.FixedExpense, error)
	Delete(id valueobject.ID) error
}
