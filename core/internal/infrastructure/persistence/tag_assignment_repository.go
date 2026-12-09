package persistence

import (
	"context"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// tagAssignmentModel maps the tag_assignments table. Exactly one of ExpenseID,
// IncomeSeriesID and RecurringSeriesID is set.
type tagAssignmentModel struct {
	ID                uuidValue  `gorm:"type:uuid;primaryKey"`
	UserID            uuidValue  `gorm:"type:uuid"`
	ExpenseID         *uuidValue `gorm:"type:uuid"`
	IncomeSeriesID    *uuidValue `gorm:"type:uuid"`
	RecurringSeriesID *uuidValue `gorm:"type:uuid"`
	TagID             uuidValue  `gorm:"type:uuid"`
	Source            string
	RuleID            *uuidValue   `gorm:"type:uuid"`
	Share             shareColumns `gorm:"embedded"`
	Dismissed         bool
	AuditModel
}

func (tagAssignmentModel) TableName() string { return "tag_assignments" }

// itemColumn is the column holding the items of kind.
func itemColumn(kind valueobject.TaggedKind) (string, error) {
	switch kind {
	case valueobject.TaggedExpense:
		return "expense_id", nil
	case valueobject.TaggedIncome:
		return "income_series_id", nil
	case valueobject.TaggedRecurringExpense:
		return "recurring_series_id", nil
	default:
		return "", fmt.Errorf("unknown tagged kind %q", kind)
	}
}

func newTagAssignmentModel(a entity.TagAssignment) tagAssignmentModel {
	m := tagAssignmentModel{
		ID:     a.ID.Value,
		UserID: a.UserID.Value,
		TagID:  a.TagID.Value,
		Source: string(a.Source),
		RuleID: uuidPtr(a.RuleID),
		Share:  newShareColumns(a.Share),
	}
	item := a.ItemID.Value
	switch a.Kind {
	case valueobject.TaggedExpense:
		m.ExpenseID = &item
	case valueobject.TaggedIncome:
		m.IncomeSeriesID = &item
	default:
		m.RecurringSeriesID = &item
	}
	return m
}

func (m tagAssignmentModel) toEntity() entity.TagAssignment {
	a := entity.TagAssignment{
		ID:     valueobject.IDFromUUID(m.ID),
		UserID: valueobject.IDFromUUID(m.UserID),
		TagID:  valueobject.IDFromUUID(m.TagID),
		Source: valueobject.TagSource(m.Source),
		RuleID: idPtr(m.RuleID),
		Share:  m.Share.toShare(),
	}
	switch {
	case m.ExpenseID != nil:
		a.Kind, a.ItemID = valueobject.TaggedExpense, valueobject.IDFromUUID(*m.ExpenseID)
	case m.IncomeSeriesID != nil:
		a.Kind, a.ItemID = valueobject.TaggedIncome, valueobject.IDFromUUID(*m.IncomeSeriesID)
	case m.RecurringSeriesID != nil:
		a.Kind, a.ItemID = valueobject.TaggedRecurringExpense, valueobject.IDFromUUID(*m.RecurringSeriesID)
	}
	return a
}

// TagAssignmentRepository implements repository.ITagAssignmentRepository.
type TagAssignmentRepository struct {
	DB *gorm.DB
}

const tagAssignmentResource = "tag assignment"

// ListByItems implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) ListByItems(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, itemIDs []valueobject.ID) ([]entity.TagAssignment, error) {
	return r.list(conn(ctx, r.DB), userID, kind, itemIDs)
}

// ListByTags implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) ListByTags(ctx context.Context, userID valueobject.ID, tagIDs []valueobject.ID) ([]entity.TagAssignment, error) {
	if len(tagIDs) == 0 {
		return nil, nil
	}
	var models []tagAssignmentModel
	err := conn(ctx, r.DB).Where("user_id = ? AND tag_id IN ?", userID.Value, uuids(tagIDs)).Order("created_at, id").Find(&models).Error
	return mapPaged(models, 0, tagAssignmentModel.toEntity).Items, err
}

// ListDismissed implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) ListDismissed(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, itemIDs []valueobject.ID) ([]entity.TagAssignment, error) {
	return r.list(conn(ctx, r.DB).Unscoped().Where("dismissed"), userID, kind, itemIDs)
}

func (r TagAssignmentRepository) list(q *gorm.DB, userID valueobject.ID, kind valueobject.TaggedKind, itemIDs []valueobject.ID) ([]entity.TagAssignment, error) {
	column, err := itemColumn(kind)
	if err != nil || len(itemIDs) == 0 {
		return nil, err
	}
	var models []tagAssignmentModel
	err = q.Where("user_id = ? AND "+column+" IN ?", userID.Value, uuids(itemIDs)).Order("created_at, id").Find(&models).Error
	return mapPaged(models, 0, tagAssignmentModel.toEntity).Items, err
}

// Create implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) Create(ctx context.Context, assignments []entity.TagAssignment) error {
	if len(assignments) == 0 {
		return nil
	}
	db := conn(ctx, r.DB)
	models := make([]tagAssignmentModel, len(assignments))
	pairs := map[valueobject.TaggedKind][][]any{}
	for i, a := range assignments {
		models[i] = newTagAssignmentModel(a)
		pairs[a.Kind] = append(pairs[a.Kind], []any{a.ItemID.Value, a.TagID.Value})
	}
	// Adding a tag by hand again clears its dismissal: one UPDATE per kind.
	for kind, kindPairs := range pairs {
		column, err := itemColumn(kind)
		if err != nil {
			return err
		}
		if err := db.Unscoped().Model(&tagAssignmentModel{}).
			Where("dismissed AND user_id = ? AND ("+column+", tag_id) IN ?", assignments[0].UserID.Value, kindPairs).
			Updates(map[string]any{"dismissed": false}).Error; err != nil {
			return err
		}
	}
	return mapError(db.Create(&models).Error, tagAssignmentResource, "the item already has this tag")
}

// Update implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) Update(ctx context.Context, a entity.TagAssignment) error {
	m := newTagAssignmentModel(a)
	res := conn(ctx, r.DB).Model(&tagAssignmentModel{}).Where("id = ? AND user_id = ?", m.ID, m.UserID).Updates(map[string]any{
		"source": m.Source, "rule_id": m.RuleID, "share_bps": m.Share.ShareBps, "share_amount_cents": m.Share.ShareAmountCents,
	})
	return expectOne(res.RowsAffected, res.Error, tagAssignmentResource)
}

// Remove implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) Remove(ctx context.Context, userID valueobject.ID, ids []valueobject.ID, dismiss bool) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := softDeleteSetting(ctx, r.DB, &tagAssignmentModel{}, map[string]any{"dismissed": dismiss},
		"user_id = ? AND id IN ?", userID.Value, uuids(ids))
	return err
}

// DetachRules implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) DetachRules(ctx context.Context, userID valueobject.ID, ruleIDs []valueobject.ID) (int64, error) {
	if len(ruleIDs) == 0 {
		return 0, nil
	}
	res := conn(ctx, r.DB).Model(&tagAssignmentModel{}).
		Where("user_id = ? AND source = ? AND rule_id IN ?", userID.Value, string(valueobject.TagRule), uuids(ruleIDs)).
		Updates(map[string]any{"source": string(valueobject.TagManual), "rule_id": nil})
	return res.RowsAffected, res.Error
}

// DeleteByItems implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) DeleteByItems(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, itemIDs []valueobject.ID) error {
	column, err := itemColumn(kind)
	if err != nil || len(itemIDs) == 0 {
		return err
	}
	_, err = SoftDelete(ctx, r.DB, &tagAssignmentModel{}, "user_id = ? AND "+column+" IN ?", userID.Value, uuids(itemIDs))
	return err
}

// DeleteByTag implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) DeleteByTag(ctx context.Context, userID, tagID valueobject.ID) error {
	_, err := SoftDelete(ctx, r.DB, &tagAssignmentModel{}, "user_id = ? AND tag_id = ?", userID.Value, tagID.Value)
	return err
}

// ItemsWithTags implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) ItemsWithTags(ctx context.Context, userID valueobject.ID, kind valueobject.TaggedKind, sel repository.TagSelection) ([]valueobject.ID, error) {
	q, err := itemsWithTags(conn(ctx, r.DB), userID, kind, sel)
	if err != nil {
		return nil, err
	}
	var ids []uuidValue
	if err := q.Pluck("item", &ids).Error; err != nil {
		return nil, err
	}
	out := make([]valueobject.ID, len(ids))
	for i, id := range ids {
		out[i] = valueobject.IDFromUUID(id)
	}
	return out, nil
}

// itemsWithTags builds a query whose single column "item" lists the items of kind the
// selection matches: with any of the tags, or with every one of them.
func itemsWithTags(db *gorm.DB, userID valueobject.ID, kind valueobject.TaggedKind, sel repository.TagSelection) (*gorm.DB, error) {
	column, err := itemColumn(kind)
	if err != nil {
		return nil, err
	}
	q := db.Session(&gorm.Session{NewDB: true}).Model(&tagAssignmentModel{}).
		Select(column+" AS item").
		Where("user_id = ? AND "+column+" IS NOT NULL AND tag_id IN ?", userID.Value, uuids(sel.TagIDs)).
		Group(column)
	if sel.Match == valueobject.MatchAllTags {
		q = q.Having("COUNT(DISTINCT tag_id) = ?", len(distinctIDs(sel.TagIDs)))
	}
	return q, nil
}

func distinctIDs(ids []valueobject.ID) map[valueobject.ID]bool {
	out := make(map[valueobject.ID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

// CountShares implements repository.ITagAssignmentRepository.
func (r TagAssignmentRepository) CountShares(ctx context.Context, userID, tagID valueobject.ID) (int64, error) {
	var n int64
	err := conn(ctx, r.DB).Model(&tagAssignmentModel{}).
		Where("user_id = ? AND tag_id = ? AND (share_bps IS NOT NULL OR share_amount_cents IS NOT NULL)", userID.Value, tagID.Value).
		Count(&n).Error
	return n, err
}
