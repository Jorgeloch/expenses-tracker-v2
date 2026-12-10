package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IInvoiceImportRepository persists invoice imports and their preview rows.
type IInvoiceImportRepository interface {
	Create(ctx context.Context, imp entity.InvoiceImport) error
	// FindByID returns the import with its rows ordered by position.
	FindByID(ctx context.Context, userID, id valueobject.ID) (entity.InvoiceImport, error)
	// ListByUser returns a page of the user's imports without rows, newest first.
	ListByUser(ctx context.Context, userID valueobject.ID, page Page) (Paged[entity.InvoiceImport], error)
	// Update saves the status, competence and error. When the import has rows and none are
	// stored yet, it stores them too.
	Update(ctx context.Context, imp entity.InvoiceImport) error
	// FailInterrupted marks every import still in progress as FAILED with reason. It runs at
	// startup, since the queue doesn't survive a restart. It returns how many it changed.
	FailInterrupted(ctx context.Context, reason string) (int64, error)
}
