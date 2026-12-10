package testsupport

import (
	"context"
	"fmt"
	"slices"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryInvoiceImports implements repository.IInvoiceImportRepository.
type InMemoryInvoiceImports struct {
	Table[entity.InvoiceImport]
}

func ownedImport(userID, id valueobject.ID) func(entity.InvoiceImport) bool {
	return func(i entity.InvoiceImport) bool { return i.ID == id && i.UserID == userID }
}

// Create implements repository.IInvoiceImportRepository.
func (r *InMemoryInvoiceImports) Create(ctx context.Context, imp entity.InvoiceImport) error {
	r.insert(ctx, imp)
	return nil
}

// FindByID implements repository.IInvoiceImportRepository.
func (r *InMemoryInvoiceImports) FindByID(_ context.Context, userID, id valueobject.ID) (entity.InvoiceImport, error) {
	if i, ok := r.first(ownedImport(userID, id)); ok {
		i.Rows = slices.Clone(i.Rows)
		return i, nil
	}
	return entity.InvoiceImport{}, notFound("invoice import")
}

// ListByUser implements repository.IInvoiceImportRepository.
func (r *InMemoryInvoiceImports) ListByUser(_ context.Context, userID valueobject.ID, page repository.Page) (repository.Paged[entity.InvoiceImport], error) {
	out := r.live(func(i entity.InvoiceImport) bool { return i.UserID == userID })
	slices.Reverse(out)
	for i := range out {
		out[i].Rows = nil
	}
	return pageOf(out, page), nil
}

// Update implements repository.IInvoiceImportRepository, refusing changes the stored status
// can't make, like the real one.
func (r *InMemoryInvoiceImports) Update(_ context.Context, imp entity.InvoiceImport) error {
	allowed := imp.Status.Predecessors()
	n := r.replace(
		func(i entity.InvoiceImport) bool {
			return i.ID == imp.ID && i.UserID == imp.UserID && slices.Contains(allowed, i.Status)
		},
		func(i *entity.InvoiceImport) {
			i.Status, i.Competence, i.Error = imp.Status, imp.Competence, imp.Error
			if len(i.Rows) == 0 {
				i.Rows = slices.Clone(imp.Rows)
			}
		})
	if n == 0 {
		return fmt.Errorf("%w: the invoice import changed in the meantime", domainerr.ErrConflict)
	}
	return nil
}

// FailInterrupted implements repository.IInvoiceImportRepository.
func (r *InMemoryInvoiceImports) FailInterrupted(_ context.Context, reason string) (int64, error) {
	return int64(r.replace(
		func(i entity.InvoiceImport) bool { return i.Status.InProgress() },
		func(i *entity.InvoiceImport) { i.Status, i.Error = valueobject.ImportFailed, reason },
	)), nil
}
