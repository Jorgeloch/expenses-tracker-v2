package persistence

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"gorm.io/gorm"
)

// findPage loads a page of the rows q selects, in order, and counts all of them. q must
// have no ORDER BY (Postgres rejects it in the count). load can add what the count
// doesn't need, like preloads; nil loads q as is.
func findPage[M any](q *gorm.DB, order string, page repository.Page, load func(*gorm.DB) *gorm.DB, out *[]M) (int64, error) {
	find := q.Session(&gorm.Session{}).Order(order)
	if load != nil {
		find = load(find)
	}
	if page.IsAll() {
		err := find.Find(out).Error
		return int64(len(*out)), err
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Model(new(M)).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, find.Offset(page.Offset).Limit(page.Limit).Find(out).Error
}

// mapPaged maps the models of a page to entities.
func mapPaged[M, E any](models []M, total int64, toEntity func(M) E) repository.Paged[E] {
	items := make([]E, len(models))
	for i, m := range models {
		items[i] = toEntity(m)
	}
	return repository.Paged[E]{Items: items, Total: total}
}
