package persistence

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
)

// tagModel maps the tags table.
type tagModel struct {
	ID       uuidValue `gorm:"type:uuid;primaryKey"`
	UserID   uuidValue `gorm:"type:uuid"`
	Name     string
	Color    string
	IsPerson bool
	AuditModel
}

func (tagModel) TableName() string { return "tags" }

func newTagModel(t entity.Tag) tagModel {
	return tagModel{ID: t.ID.Value, UserID: t.UserID.Value, Name: t.Name, Color: t.Color, IsPerson: t.IsPerson}
}

func (m tagModel) toEntity() entity.Tag {
	return entity.Tag{
		ID:       valueobject.IDFromUUID(m.ID),
		UserID:   valueobject.IDFromUUID(m.UserID),
		Name:     m.Name,
		Color:    m.Color,
		IsPerson: m.IsPerson,
	}
}

// TagRepository implements repository.ITagRepository.
type TagRepository struct {
	DB *gorm.DB
}

const (
	tagResource = "tag"
	tagConflict = "you already have a tag with this name"
)

// Create implements repository.ITagRepository.
func (r TagRepository) Create(ctx context.Context, t entity.Tag) error {
	m := newTagModel(t)
	return mapError(conn(ctx, r.DB).Create(&m).Error, tagResource, tagConflict)
}

// FindByID implements repository.ITagRepository.
func (r TagRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (entity.Tag, error) {
	var m tagModel
	if err := conn(ctx, r.DB).First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error; err != nil {
		return entity.Tag{}, mapError(err, tagResource, "")
	}
	return m.toEntity(), nil
}

// FindByIDs implements repository.ITagRepository.
func (r TagRepository) FindByIDs(ctx context.Context, userID valueobject.ID, ids []valueobject.ID) ([]entity.Tag, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []tagModel
	err := conn(ctx, r.DB).Where("user_id = ? AND id IN ?", userID.Value, uuids(ids)).Order("lower(name), id").Find(&models).Error
	return mapPaged(models, 0, tagModel.toEntity).Items, err
}

// ListByUser implements repository.ITagRepository.
func (r TagRepository) ListByUser(ctx context.Context, userID valueobject.ID, f repository.TagFilter, page repository.Page) (repository.Paged[entity.Tag], error) {
	q := conn(ctx, r.DB).Where("user_id = ?", userID.Value)
	if f.IsPerson != nil {
		q = q.Where("is_person = ?", *f.IsPerson)
	}
	var models []tagModel
	total, err := findPage(q, "lower(name), id", page, nil, &models)
	return mapPaged(models, total, tagModel.toEntity), err
}

// Update implements repository.ITagRepository.
func (r TagRepository) Update(ctx context.Context, t entity.Tag) error {
	res := conn(ctx, r.DB).Model(&tagModel{}).
		Where("id = ? AND user_id = ?", t.ID.Value, t.UserID.Value).
		Updates(map[string]any{"name": t.Name, "color": t.Color, "is_person": t.IsPerson})
	if res.Error != nil {
		return mapError(res.Error, tagResource, tagConflict)
	}
	return expectOne(res.RowsAffected, nil, tagResource)
}

// SoftDelete implements repository.ITagRepository.
func (r TagRepository) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &tagModel{}, "id = ? AND user_id = ?", id.Value, userID.Value)
	return expectOne(n, err, tagResource)
}
