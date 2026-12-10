package persistence

import (
	"context"
	"maps"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// recurringExpenseModel maps the recurring_expenses table.
type recurringExpenseModel struct {
	ID            uuidValue `gorm:"type:uuid;primaryKey"`
	UserID        uuidValue `gorm:"type:uuid"`
	SeriesID      uuidValue `gorm:"type:uuid"`
	Description   string
	AmountCents   int64
	BankAccountID *uuidValue        `gorm:"type:uuid"`
	CardID        *uuidValue        `gorm:"type:uuid"`
	Rule          recurrenceColumns `gorm:"embedded"`
	AuditModel
}

func (recurringExpenseModel) TableName() string { return "recurring_expenses" }

func newRecurringExpenseModel(e entity.RecurringExpense) recurringExpenseModel {
	return recurringExpenseModel{
		ID:            e.ID.Value,
		UserID:        e.UserID.Value,
		SeriesID:      e.SeriesID.Value,
		Description:   e.Description,
		AmountCents:   e.Amount.Cents,
		BankAccountID: uuidPtr(e.BankAccountID),
		CardID:        uuidPtr(e.CardID),
		Rule:          newRecurrenceColumns(&e.Recurrence),
	}
}

func (m recurringExpenseModel) toEntity() entity.RecurringExpense {
	e := entity.RecurringExpense{
		ID:            valueobject.IDFromUUID(m.ID),
		UserID:        valueobject.IDFromUUID(m.UserID),
		SeriesID:      valueobject.IDFromUUID(m.SeriesID),
		Description:   m.Description,
		Amount:        valueobject.NewMoney(m.AmountCents),
		BankAccountID: idPtr(m.BankAccountID),
		CardID:        idPtr(m.CardID),
	}
	if r := m.Rule.toRecurrence(); r != nil {
		e.Recurrence = *r
	}
	return e
}

// RecurringExpenseRepository implements repository.IRecurringExpenseRepository.
type RecurringExpenseRepository struct {
	DB *gorm.DB
}

const recurringExpenseResource = "recurring expense"

// Create implements repository.IRecurringExpenseRepository.
func (r RecurringExpenseRepository) Create(ctx context.Context, e entity.RecurringExpense) error {
	m := newRecurringExpenseModel(e)
	return mapError(conn(ctx, r.DB).Create(&m).Error, recurringExpenseResource, "recurring expense already exists")
}

// FindByID implements repository.IRecurringExpenseRepository.
func (r RecurringExpenseRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (entity.RecurringExpense, error) {
	var m recurringExpenseModel
	if err := conn(ctx, r.DB).First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error; err != nil {
		return entity.RecurringExpense{}, mapError(err, recurringExpenseResource, "")
	}
	return m.toEntity(), nil
}

// ListInRange implements repository.IRecurringExpenseRepository.
func (r RecurringExpenseRepository) ListInRange(ctx context.Context, userID valueobject.ID, from, to time.Time) ([]entity.RecurringExpense, error) {
	var models []recurringExpenseModel
	err := conn(ctx, r.DB).Where("user_id = ?", userID.Value).Where(activeInRange, to, from).
		Order("start_date, id").Find(&models).Error
	return toRecurringExpenses(models), err
}

// ListBySeries implements repository.IRecurringExpenseRepository.
func (r RecurringExpenseRepository) ListBySeries(ctx context.Context, userID, seriesID valueobject.ID) ([]entity.RecurringExpense, error) {
	var models []recurringExpenseModel
	err := conn(ctx, r.DB).Where("user_id = ? AND series_id = ?", userID.Value, seriesID.Value).
		Order("start_date, id").Find(&models).Error
	return toRecurringExpenses(models), err
}

// Update implements repository.IRecurringExpenseRepository.
func (r RecurringExpenseRepository) Update(ctx context.Context, e entity.RecurringExpense) error {
	m := newRecurringExpenseModel(e)
	columns := map[string]any{
		"description":     m.Description,
		"amount_cents":    m.AmountCents,
		"bank_account_id": m.BankAccountID,
		"card_id":         m.CardID,
	}
	maps.Copy(columns, m.Rule.updates())
	res := conn(ctx, r.DB).Model(&recurringExpenseModel{}).Where("id = ? AND user_id = ?", m.ID, m.UserID).Updates(columns)
	return expectOne(res.RowsAffected, res.Error, recurringExpenseResource)
}

// SoftDeleteSeries implements repository.IRecurringExpenseRepository.
func (r RecurringExpenseRepository) SoftDeleteSeries(ctx context.Context, userID, seriesID valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &recurringExpenseModel{}, "series_id = ? AND user_id = ?", seriesID.Value, userID.Value)
	return expectOne(n, err, recurringExpenseResource)
}

// CountByBankAccount implements repository.IRecurringExpenseRepository.
func (r RecurringExpenseRepository) CountByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) (int64, error) {
	var n int64
	err := conn(ctx, r.DB).Model(&recurringExpenseModel{}).
		Where("user_id = ? AND bank_account_id = ?", userID.Value, bankAccountID.Value).Count(&n).Error
	return n, err
}

func toRecurringExpenses(models []recurringExpenseModel) []entity.RecurringExpense {
	out := make([]entity.RecurringExpense, len(models))
	for i, m := range models {
		out[i] = m.toEntity()
	}
	return out
}
