package repository

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type IExpenseRepository interface {
	Save(entity.Expense) error
	FindByID(id valueobject.ID) (entity.Expense, error)
	FindAll() ([]entity.Expense, error)
	Delete(id valueobject.ID) error
}
