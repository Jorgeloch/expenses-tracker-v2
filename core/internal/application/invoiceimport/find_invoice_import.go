package invoiceimport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// findImport loads one of the acting user's imports by the ID given in the request.
func findImport(ctx context.Context, imports repository.IInvoiceImportRepository, id string) (entity.InvoiceImport, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return entity.InvoiceImport{}, err
	}
	importID, err := application.ParseResourceID(id, "invoice import")
	if err != nil {
		return entity.InvoiceImport{}, err
	}
	return imports.FindByID(ctx, userID, importID)
}
