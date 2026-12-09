package persistence

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// cardModel maps the cards table.
type cardModel struct {
	ID            uuidValue `gorm:"type:uuid;primaryKey"`
	UserID        uuidValue `gorm:"type:uuid"`
	BankAccountID uuidValue `gorm:"type:uuid"`
	LastDigits    string
	Nickname      string
	AuditModel
}

func (cardModel) TableName() string { return "cards" }

func newCardModel(c entity.Card) cardModel {
	return cardModel{
		ID:            c.ID.Value,
		UserID:        c.UserID.Value,
		BankAccountID: c.BankAccountID.Value,
		LastDigits:    c.LastDigits,
		Nickname:      c.Nickname,
	}
}

func (m cardModel) toEntity() entity.Card {
	return entity.Card{
		ID:            valueobject.IDFromUUID(m.ID),
		UserID:        valueobject.IDFromUUID(m.UserID),
		BankAccountID: valueobject.IDFromUUID(m.BankAccountID),
		LastDigits:    m.LastDigits,
		Nickname:      m.Nickname,
	}
}

// CardRepository implements repository.ICardRepository.
type CardRepository struct {
	DB *gorm.DB
}

const (
	cardResource = "card"
	cardConflict = "the bank account already has a card with these last digits"
)

// Create implements repository.ICardRepository.
func (r CardRepository) Create(ctx context.Context, c entity.Card) error {
	m := newCardModel(c)
	return mapError(conn(ctx, r.DB).Create(&m).Error, cardResource, cardConflict)
}

// FindByID implements repository.ICardRepository.
func (r CardRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (entity.Card, error) {
	var m cardModel
	if err := conn(ctx, r.DB).First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error; err != nil {
		return entity.Card{}, mapError(err, cardResource, "")
	}
	return m.toEntity(), nil
}

// ListByBankAccount implements repository.ICardRepository.
func (r CardRepository) ListByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID, page repository.Page) (repository.Paged[entity.Card], error) {
	var models []cardModel
	q := conn(ctx, r.DB).Where("user_id = ? AND bank_account_id = ?", userID.Value, bankAccountID.Value)
	total, err := findPage(q, "last_digits, id", page, nil, &models)
	return mapPaged(models, total, cardModel.toEntity), err
}

// Update implements repository.ICardRepository.
func (r CardRepository) Update(ctx context.Context, c entity.Card) error {
	m := newCardModel(c)
	res := conn(ctx, r.DB).Model(&cardModel{}).
		Where("id = ? AND user_id = ?", m.ID, m.UserID).
		Updates(map[string]any{"last_digits": m.LastDigits, "nickname": m.Nickname})
	if res.Error != nil {
		return mapError(res.Error, cardResource, cardConflict)
	}
	return expectOne(res.RowsAffected, nil, cardResource)
}

// SoftDelete implements repository.ICardRepository.
func (r CardRepository) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &cardModel{}, "id = ? AND user_id = ?", id.Value, userID.Value)
	return expectOne(n, err, cardResource)
}

// SoftDeleteByBankAccount implements repository.ICardRepository.
func (r CardRepository) SoftDeleteByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) error {
	_, err := SoftDelete(ctx, r.DB, &cardModel{}, "bank_account_id = ? AND user_id = ?", bankAccountID.Value, userID.Value)
	return err
}
