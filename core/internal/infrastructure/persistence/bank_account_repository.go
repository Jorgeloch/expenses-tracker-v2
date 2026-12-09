package persistence

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// bankAccountModel maps the bank_accounts table.
type bankAccountModel struct {
	ID         uuidValue `gorm:"type:uuid;primaryKey"`
	UserID     uuidValue `gorm:"type:uuid"`
	BankCode   string
	Nickname   string
	ClosingDay int
	DueDay     int
	AuditModel
}

func (bankAccountModel) TableName() string { return "bank_accounts" }

func newBankAccountModel(a entity.BankAccount) bankAccountModel {
	return bankAccountModel{
		ID:         a.ID.Value,
		UserID:     a.UserID.Value,
		BankCode:   a.BankCode,
		Nickname:   a.Nickname,
		ClosingDay: a.ClosingDay,
		DueDay:     a.DueDay,
	}
}

func (m bankAccountModel) toEntity() entity.BankAccount {
	return entity.BankAccount{
		ID:         valueobject.IDFromUUID(m.ID),
		UserID:     valueobject.IDFromUUID(m.UserID),
		BankCode:   m.BankCode,
		Nickname:   m.Nickname,
		ClosingDay: m.ClosingDay,
		DueDay:     m.DueDay,
	}
}

// BankAccountRepository implements repository.IBankAccountRepository.
type BankAccountRepository struct {
	DB *gorm.DB
}

const bankAccountResource = "bank account"

// Create implements repository.IBankAccountRepository.
func (r BankAccountRepository) Create(ctx context.Context, a entity.BankAccount) error {
	m := newBankAccountModel(a)
	return mapError(conn(ctx, r.DB).Create(&m).Error, bankAccountResource, "bank account already exists")
}

// FindByID implements repository.IBankAccountRepository.
func (r BankAccountRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (entity.BankAccount, error) {
	var m bankAccountModel
	err := conn(ctx, r.DB).First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error
	if err != nil {
		return entity.BankAccount{}, mapError(err, bankAccountResource, "")
	}
	return m.toEntity(), nil
}

// ListByUser implements repository.IBankAccountRepository.
func (r BankAccountRepository) ListByUser(ctx context.Context, userID valueobject.ID, page repository.Page) (repository.Paged[entity.BankAccount], error) {
	var models []bankAccountModel
	q := conn(ctx, r.DB).Where("user_id = ?", userID.Value)
	total, err := findPage(q, "created_at, id", page, nil, &models)
	return mapPaged(models, total, bankAccountModel.toEntity), err
}

// Update implements repository.IBankAccountRepository.
func (r BankAccountRepository) Update(ctx context.Context, a entity.BankAccount) error {
	m := newBankAccountModel(a)
	res := conn(ctx, r.DB).Model(&bankAccountModel{}).
		Where("id = ? AND user_id = ?", m.ID, m.UserID).
		Updates(map[string]any{"nickname": m.Nickname, "closing_day": m.ClosingDay, "due_day": m.DueDay})
	return expectOne(res.RowsAffected, res.Error, bankAccountResource)
}

// SoftDelete implements repository.IBankAccountRepository.
func (r BankAccountRepository) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &bankAccountModel{}, "id = ? AND user_id = ?", id.Value, userID.Value)
	return expectOne(n, err, bankAccountResource)
}
