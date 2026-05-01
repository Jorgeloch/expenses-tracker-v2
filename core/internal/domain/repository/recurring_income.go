package repository

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type IRecurringIncomeRepository interface {
	Save(recurringIncome entity.RecurringIncome) error
	FindByID(id valueobject.ID) (entity.RecurringIncome, error)
	FindAll() ([]entity.RecurringIncome, error)
	Delete(id valueobject.ID) error
}
