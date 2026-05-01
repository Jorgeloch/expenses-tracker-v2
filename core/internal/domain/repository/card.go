package repository

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type ICardRepository interface {
	Save(entity.Card) error
	FindByID(id valueobject.ID) (entity.Card, error)
	FindAll() ([]entity.Card, error)
	Delete(id valueobject.ID) error
}
