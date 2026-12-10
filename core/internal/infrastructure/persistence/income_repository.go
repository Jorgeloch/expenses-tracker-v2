package persistence

import (
	"context"
	"maps"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// incomeModel maps the incomes table.
type incomeModel struct {
	ID          uuidValue `gorm:"type:uuid;primaryKey"`
	UserID      uuidValue `gorm:"type:uuid"`
	SeriesID    uuidValue `gorm:"type:uuid"`
	Description string
	AmountCents int64
	IsRecurring bool
	Date        *time.Time        `gorm:"type:date"`
	Rule        recurrenceColumns `gorm:"embedded"`
	AuditModel
}

func (incomeModel) TableName() string { return "incomes" }

func newIncomeModel(i entity.Income) incomeModel {
	m := incomeModel{
		ID:          i.ID.Value,
		UserID:      i.UserID.Value,
		SeriesID:    i.SeriesID.Value,
		Description: i.Description,
		AmountCents: i.Amount.Cents,
		IsRecurring: i.IsRecurring,
		Rule:        newRecurrenceColumns(i.Recurrence),
	}
	if !i.IsRecurring {
		date := i.Date
		m.Date = &date
	}
	return m
}

func (m incomeModel) toEntity() entity.Income {
	i := entity.Income{
		ID:          valueobject.IDFromUUID(m.ID),
		UserID:      valueobject.IDFromUUID(m.UserID),
		SeriesID:    valueobject.IDFromUUID(m.SeriesID),
		Description: m.Description,
		Amount:      valueobject.NewMoney(m.AmountCents),
		IsRecurring: m.IsRecurring,
		Recurrence:  m.Rule.toRecurrence(),
	}
	if m.Date != nil {
		i.Date = valueobject.DateOf(*m.Date)
	}
	return i
}

// IncomeRepository implements repository.IIncomeRepository.
type IncomeRepository struct {
	DB *gorm.DB
}

const incomeResource = "income"

// Create implements repository.IIncomeRepository.
func (r IncomeRepository) Create(ctx context.Context, i entity.Income) error {
	m := newIncomeModel(i)
	return mapError(conn(ctx, r.DB).Create(&m).Error, incomeResource, "income already exists")
}

// FindByID implements repository.IIncomeRepository.
func (r IncomeRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (entity.Income, error) {
	var m incomeModel
	if err := conn(ctx, r.DB).First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error; err != nil {
		return entity.Income{}, mapError(err, incomeResource, "")
	}
	return m.toEntity(), nil
}

// ListInRange implements repository.IIncomeRepository.
func (r IncomeRepository) ListInRange(ctx context.Context, userID valueobject.ID, from, to time.Time) ([]entity.Income, error) {
	var models []incomeModel
	err := conn(ctx, r.DB).Where("user_id = ?", userID.Value).
		Where(r.DB.Session(&gorm.Session{NewDB: true}).Where("NOT is_recurring AND date BETWEEN ? AND ?", from, to).
			Or("is_recurring AND "+activeInRange, to, from)).
		Order("coalesce(date, start_date), id").Find(&models).Error
	return toIncomes(models), err
}

// ListBySeries implements repository.IIncomeRepository.
func (r IncomeRepository) ListBySeries(ctx context.Context, userID, seriesID valueobject.ID) ([]entity.Income, error) {
	var models []incomeModel
	err := conn(ctx, r.DB).Where("user_id = ? AND series_id = ?", userID.Value, seriesID.Value).
		Order("coalesce(start_date, date), id").Find(&models).Error
	return toIncomes(models), err
}

// Update implements repository.IIncomeRepository.
func (r IncomeRepository) Update(ctx context.Context, i entity.Income) error {
	m := newIncomeModel(i)
	columns := map[string]any{"description": m.Description, "amount_cents": m.AmountCents, "date": m.Date}
	maps.Copy(columns, m.Rule.updates())
	res := conn(ctx, r.DB).Model(&incomeModel{}).Where("id = ? AND user_id = ?", m.ID, m.UserID).Updates(columns)
	return expectOne(res.RowsAffected, res.Error, incomeResource)
}

// SoftDeleteSeries implements repository.IIncomeRepository.
func (r IncomeRepository) SoftDeleteSeries(ctx context.Context, userID, seriesID valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &incomeModel{}, "series_id = ? AND user_id = ?", seriesID.Value, userID.Value)
	return expectOne(n, err, incomeResource)
}

func toIncomes(models []incomeModel) []entity.Income {
	out := make([]entity.Income, len(models))
	for i, m := range models {
		out[i] = m.toEntity()
	}
	return out
}
