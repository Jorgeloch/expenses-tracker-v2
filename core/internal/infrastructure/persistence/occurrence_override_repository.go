package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// occurrenceOverrideModel maps the occurrence_overrides table. Exactly one of IncomeID and
// RecurringExpenseID is set.
type occurrenceOverrideModel struct {
	ID                 uuidValue  `gorm:"type:uuid;primaryKey"`
	IncomeID           *uuidValue `gorm:"type:uuid"`
	RecurringExpenseID *uuidValue `gorm:"type:uuid"`
	ScheduledDate      time.Time  `gorm:"type:date"`
	AmountCents        *int64
	Skipped            bool
	AuditModel
}

func (occurrenceOverrideModel) TableName() string { return "occurrence_overrides" }

func (m occurrenceOverrideModel) toEntity() entity.OccurrenceOverride {
	o := entity.OccurrenceOverride{
		ID:      valueobject.IDFromUUID(m.ID),
		Date:    valueobject.DateOf(m.ScheduledDate),
		Skipped: m.Skipped,
	}
	if m.IncomeID != nil {
		o.ParentKind, o.ParentID = entity.OverrideOfIncome, valueobject.IDFromUUID(*m.IncomeID)
	} else if m.RecurringExpenseID != nil {
		o.ParentKind, o.ParentID = entity.OverrideOfRecurringExpense, valueobject.IDFromUUID(*m.RecurringExpenseID)
	}
	if m.AmountCents != nil {
		amount := valueobject.NewMoney(*m.AmountCents)
		o.Amount = &amount
	}
	return o
}

// OccurrenceOverrideRepository implements repository.IOccurrenceOverrideRepository.
type OccurrenceOverrideRepository struct {
	DB *gorm.DB
}

const overrideResource = "occurrence override"

// parentColumn is the FK column of the parent kind.
func parentColumn(kind entity.OverrideParentKind) (string, error) {
	switch kind {
	case entity.OverrideOfIncome:
		return "income_id", nil
	case entity.OverrideOfRecurringExpense:
		return "recurring_expense_id", nil
	default:
		return "", fmt.Errorf("unknown override parent kind %q", kind)
	}
}

// Save implements repository.IOccurrenceOverrideRepository.
func (r OccurrenceOverrideRepository) Save(ctx context.Context, o entity.OccurrenceOverride) error {
	column, err := parentColumn(o.ParentKind)
	if err != nil {
		return err
	}
	var amount *int64
	if o.Amount != nil {
		amount = &o.Amount.Cents
	}
	db := conn(ctx, r.DB)

	var existing occurrenceOverrideModel
	err = db.First(&existing, column+" = ? AND scheduled_date = ?", o.ParentID.Value, o.Date).Error
	switch {
	case err == nil:
		return db.Model(&occurrenceOverrideModel{}).Where("id = ?", existing.ID).
			Updates(map[string]any{"amount_cents": amount, "skipped": o.Skipped}).Error
	case errors.Is(err, gorm.ErrRecordNotFound):
		m := occurrenceOverrideModel{ID: o.ID.Value, ScheduledDate: o.Date, AmountCents: amount, Skipped: o.Skipped}
		parent := o.ParentID.Value
		if o.ParentKind == entity.OverrideOfIncome {
			m.IncomeID = &parent
		} else {
			m.RecurringExpenseID = &parent
		}
		return mapError(db.Create(&m).Error, overrideResource, "this occurrence already has an override")
	default:
		return err
	}
}

// ListByParents implements repository.IOccurrenceOverrideRepository.
func (r OccurrenceOverrideRepository) ListByParents(ctx context.Context, kind entity.OverrideParentKind, parentIDs []valueobject.ID) ([]entity.OccurrenceOverride, error) {
	column, err := parentColumn(kind)
	if err != nil || len(parentIDs) == 0 {
		return nil, err
	}
	var models []occurrenceOverrideModel
	if err := conn(ctx, r.DB).Where(column+" IN ?", uuids(parentIDs)).Order("scheduled_date").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]entity.OccurrenceOverride, len(models))
	for i, m := range models {
		out[i] = m.toEntity()
	}
	return out, nil
}

// Delete implements repository.IOccurrenceOverrideRepository.
func (r OccurrenceOverrideRepository) Delete(ctx context.Context, kind entity.OverrideParentKind, parentID valueobject.ID, date time.Time) error {
	column, err := parentColumn(kind)
	if err != nil {
		return err
	}
	n, err := SoftDelete(ctx, r.DB, &occurrenceOverrideModel{}, column+" = ? AND scheduled_date = ?", parentID.Value, date)
	return expectOne(n, err, overrideResource)
}

// Move implements repository.IOccurrenceOverrideRepository.
func (r OccurrenceOverrideRepository) Move(ctx context.Context, kind entity.OverrideParentKind, fromParent, toParent valueobject.ID, from time.Time) error {
	column, err := parentColumn(kind)
	if err != nil {
		return err
	}
	return conn(ctx, r.DB).Model(&occurrenceOverrideModel{}).
		Where(column+" = ? AND scheduled_date >= ?", fromParent.Value, from).
		Update(column, toParent.Value).Error
}

// DeleteByParents implements repository.IOccurrenceOverrideRepository.
func (r OccurrenceOverrideRepository) DeleteByParents(ctx context.Context, kind entity.OverrideParentKind, parentIDs []valueobject.ID) error {
	column, err := parentColumn(kind)
	if err != nil || len(parentIDs) == 0 {
		return err
	}
	_, err = SoftDelete(ctx, r.DB, &occurrenceOverrideModel{}, column+" IN ?", uuids(parentIDs))
	return err
}
