package testsupport

import (
	"context"
	"sync"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Row is a stored value with the audit data a real database records.
type Row[T any] struct {
	Value     T
	CreatedBy valueobject.ID
	Deleted   bool
	DeletedBy valueobject.ID
}

// Table is an in-memory, soft-deleting table that keeps insertion order. Fakes build on it.
type Table[T any] struct {
	mu   sync.Mutex
	Rows []*Row[T]
}

func (t *Table[T]) insert(ctx context.Context, v T) {
	t.mu.Lock()
	defer t.mu.Unlock()
	by, _ := actor.From(ctx)
	t.Rows = append(t.Rows, &Row[T]{Value: v, CreatedBy: by})
}

// all returns every value, deleted ones included, read under the table's lock.
func (t *Table[T]) all() []T {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]T, len(t.Rows))
	for i, r := range t.Rows {
		out[i] = r.Value
	}
	return out
}

// live returns the live values matching keep, in insertion order.
func (t *Table[T]) live(keep func(T) bool) []T {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []T
	for _, r := range t.Rows {
		if !r.Deleted && keep(r.Value) {
			out = append(out, r.Value)
		}
	}
	return out
}

func (t *Table[T]) first(keep func(T) bool) (T, bool) {
	found := t.live(keep)
	if len(found) == 0 {
		var zero T
		return zero, false
	}
	return found[0], true
}

// replace overwrites the live rows matching keep with v; returns how many.
func (t *Table[T]) replace(keep func(T) bool, change func(*T)) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for _, r := range t.Rows {
		if !r.Deleted && keep(r.Value) {
			change(&r.Value)
			n++
		}
	}
	return n
}

// softDelete marks the live rows matching keep as deleted by the acting user.
func (t *Table[T]) softDelete(ctx context.Context, keep func(T) bool) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	by, _ := actor.From(ctx)
	n := 0
	for _, r := range t.Rows {
		if !r.Deleted && keep(r.Value) {
			r.Deleted, r.DeletedBy = true, by
			n++
		}
	}
	return n
}

// Deleted returns the soft-deleted values matching keep, for assertions.
func (t *Table[T]) Deleted(keep func(T) bool) []T {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []T
	for _, r := range t.Rows {
		if r.Deleted && keep(r.Value) {
			out = append(out, r.Value)
		}
	}
	return out
}
