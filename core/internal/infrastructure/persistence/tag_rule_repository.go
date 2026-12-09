package persistence

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// tagRuleModel maps the tag_rules table; its actions are in tag_rule_actions.
type tagRuleModel struct {
	ID                    uuidValue `gorm:"type:uuid;primaryKey"`
	UserID                uuidValue `gorm:"type:uuid"`
	Name                  string
	Priority              int
	Enabled               bool
	AppliesTo             string
	BankAccountID         *uuidValue `gorm:"type:uuid"`
	CardID                *uuidValue `gorm:"type:uuid"`
	DescriptionOp         *string
	DescriptionValue      *string
	DescriptionNormalized *string
	Actions               []tagRuleActionModel `gorm:"foreignKey:RuleID"`
	AuditModel
}

func (tagRuleModel) TableName() string { return "tag_rules" }

// tagRuleActionModel maps the tag_rule_actions table; Position keeps the rule's order.
type tagRuleActionModel struct {
	ID       uuidValue `gorm:"type:uuid;primaryKey"`
	RuleID   uuidValue `gorm:"type:uuid"`
	TagID    uuidValue `gorm:"type:uuid"`
	Position int
	Share    shareColumns `gorm:"embedded"`
	AuditModel
}

func (tagRuleActionModel) TableName() string { return "tag_rule_actions" }

func newTagRuleModel(r entity.TagRule) tagRuleModel {
	c := r.Conditions
	m := tagRuleModel{
		ID:            r.ID.Value,
		UserID:        r.UserID.Value,
		Name:          r.Name,
		Priority:      r.Priority,
		Enabled:       r.Enabled,
		AppliesTo:     string(r.AppliesTo),
		BankAccountID: uuidPtr(c.BankAccountID),
		CardID:        uuidPtr(c.CardID),
	}
	if d := c.Description; d != nil {
		op := string(d.Op)
		m.DescriptionOp, m.DescriptionValue, m.DescriptionNormalized = &op, &d.Value, &d.Normalized
	}
	return m
}

func newTagRuleActionModels(r entity.TagRule) ([]tagRuleActionModel, error) {
	out := make([]tagRuleActionModel, len(r.Actions))
	for i, a := range r.Actions {
		id, err := valueobject.GenerateID()
		if err != nil {
			return nil, err
		}
		out[i] = tagRuleActionModel{ID: id.Value, RuleID: r.ID.Value, TagID: a.TagID.Value, Position: i, Share: newShareColumns(a.Share)}
	}
	return out, nil
}

func (m tagRuleModel) toEntity() entity.TagRule {
	r := entity.TagRule{
		ID:        valueobject.IDFromUUID(m.ID),
		UserID:    valueobject.IDFromUUID(m.UserID),
		Name:      m.Name,
		Priority:  m.Priority,
		Enabled:   m.Enabled,
		AppliesTo: valueobject.RuleTarget(m.AppliesTo),
		Conditions: entity.RuleConditions{
			BankAccountID: idPtr(m.BankAccountID),
			CardID:        idPtr(m.CardID),
		},
		Actions: make([]entity.RuleAction, len(m.Actions)),
	}
	if m.DescriptionOp != nil {
		r.Conditions.Description = &valueobject.DescriptionCondition{
			Op:         valueobject.TextMatchOp(*m.DescriptionOp),
			Value:      *m.DescriptionValue,
			Normalized: *m.DescriptionNormalized,
		}
	}
	for i, a := range m.Actions {
		r.Actions[i] = entity.RuleAction{TagID: valueobject.IDFromUUID(a.TagID), Share: a.Share.toShare()}
	}
	return r
}

// TagRuleRepository implements repository.ITagRuleRepository.
type TagRuleRepository struct {
	DB *gorm.DB
}

const tagRuleResource = "tag rule"

func preloadActions(q *gorm.DB) *gorm.DB {
	return q.Preload("Actions", func(db *gorm.DB) *gorm.DB { return db.Order("position") })
}

// Create implements repository.ITagRuleRepository.
func (r TagRuleRepository) Create(ctx context.Context, rule entity.TagRule) error {
	m := newTagRuleModel(rule)
	actions, err := newTagRuleActionModels(rule)
	if err != nil {
		return err
	}
	db := conn(ctx, r.DB)
	if err := db.Omit("Actions").Create(&m).Error; err != nil {
		return mapError(err, tagRuleResource, "")
	}
	return r.createActions(db, actions)
}

func (r TagRuleRepository) createActions(db *gorm.DB, actions []tagRuleActionModel) error {
	if len(actions) == 0 {
		return nil
	}
	return mapError(db.Create(&actions).Error, tagRuleResource, "a rule gives each tag at most once")
}

// FindByID implements repository.ITagRuleRepository.
func (r TagRuleRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (entity.TagRule, error) {
	var m tagRuleModel
	if err := preloadActions(conn(ctx, r.DB)).First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error; err != nil {
		return entity.TagRule{}, mapError(err, tagRuleResource, "")
	}
	return m.toEntity(), nil
}

// ListByUser implements repository.ITagRuleRepository.
func (r TagRuleRepository) ListByUser(ctx context.Context, userID valueobject.ID, page repository.Page) (repository.Paged[entity.TagRule], error) {
	var models []tagRuleModel
	q := conn(ctx, r.DB).Where("user_id = ?", userID.Value)
	total, err := findPage(q, "priority, id", page, preloadActions, &models)
	return mapPaged(models, total, tagRuleModel.toEntity), err
}

// ListEnabled implements repository.ITagRuleRepository.
func (r TagRuleRepository) ListEnabled(ctx context.Context, userID valueobject.ID) ([]entity.TagRule, error) {
	return r.list(ctx, conn(ctx, r.DB).Where("user_id = ? AND enabled", userID.Value))
}

// ListByTag implements repository.ITagRuleRepository.
func (r TagRuleRepository) ListByTag(ctx context.Context, userID, tagID valueobject.ID) ([]entity.TagRule, error) {
	db := conn(ctx, r.DB)
	withTag := db.Session(&gorm.Session{NewDB: true}).Model(&tagRuleActionModel{}).Select("rule_id").Where("tag_id = ?", tagID.Value)
	return r.list(ctx, db.Where("user_id = ? AND id IN (?)", userID.Value, withTag))
}

func (r TagRuleRepository) list(_ context.Context, q *gorm.DB) ([]entity.TagRule, error) {
	var models []tagRuleModel
	err := preloadActions(q).Order("priority, id").Find(&models).Error
	return mapPaged(models, 0, tagRuleModel.toEntity).Items, err
}

// Update implements repository.ITagRuleRepository.
func (r TagRuleRepository) Update(ctx context.Context, rule entity.TagRule) error {
	m := newTagRuleModel(rule)
	actions, err := newTagRuleActionModels(rule)
	if err != nil {
		return err
	}
	db := conn(ctx, r.DB)
	res := db.Model(&tagRuleModel{}).Where("id = ? AND user_id = ?", m.ID, m.UserID).Updates(map[string]any{
		"name": m.Name, "priority": m.Priority, "enabled": m.Enabled, "applies_to": m.AppliesTo,
		"bank_account_id": m.BankAccountID, "card_id": m.CardID, "description_op": m.DescriptionOp,
		"description_value": m.DescriptionValue, "description_normalized": m.DescriptionNormalized,
	})
	if err := expectOne(res.RowsAffected, res.Error, tagRuleResource); err != nil {
		return err
	}
	if _, err := SoftDelete(ctx, r.DB, &tagRuleActionModel{}, "rule_id = ?", m.ID); err != nil {
		return err
	}
	return r.createActions(db, actions)
}

// SoftDelete implements repository.ITagRuleRepository.
func (r TagRuleRepository) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &tagRuleModel{}, "id = ? AND user_id = ?", id.Value, userID.Value)
	if err := expectOne(n, err, tagRuleResource); err != nil {
		return err
	}
	_, err = SoftDelete(ctx, r.DB, &tagRuleActionModel{}, "rule_id = ?", id.Value)
	return err
}

// DeleteByBankAccount implements repository.ITagRuleRepository.
func (r TagRuleRepository) DeleteByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) ([]valueobject.ID, error) {
	return r.deleteWhere(ctx, "user_id = ? AND bank_account_id = ?", userID.Value, bankAccountID.Value)
}

// DeleteByCard implements repository.ITagRuleRepository.
func (r TagRuleRepository) DeleteByCard(ctx context.Context, userID, cardID valueobject.ID) ([]valueobject.ID, error) {
	return r.deleteWhere(ctx, "user_id = ? AND card_id = ?", userID.Value, cardID.Value)
}

func (r TagRuleRepository) deleteWhere(ctx context.Context, query string, args ...any) ([]valueobject.ID, error) {
	var ids []uuidValue
	if err := conn(ctx, r.DB).Model(&tagRuleModel{}).Where(query, args...).Pluck("id", &ids).Error; err != nil || len(ids) == 0 {
		return nil, err
	}
	if _, err := SoftDelete(ctx, r.DB, &tagRuleActionModel{}, "rule_id IN ?", ids); err != nil {
		return nil, err
	}
	if _, err := SoftDelete(ctx, r.DB, &tagRuleModel{}, "id IN ?", ids); err != nil {
		return nil, err
	}
	out := make([]valueobject.ID, len(ids))
	for i, id := range ids {
		out[i] = valueobject.IDFromUUID(id)
	}
	return out, nil
}
