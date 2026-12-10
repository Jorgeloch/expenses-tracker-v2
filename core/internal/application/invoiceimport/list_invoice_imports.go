package invoiceimport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListInvoiceImports returns the user's imports, newest first, without their previews.
type ListInvoiceImports struct {
	Imports repository.IInvoiceImportRepository
}

// Execute lists the imports.
func (uc ListInvoiceImports) Execute(ctx context.Context) ([]dto.InvoiceImportDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return nil, err
	}
	imports, err := uc.Imports.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.InvoiceImportDTO, len(imports))
	for i, imp := range imports {
		imp.Rows = nil
		out[i] = toInvoiceImportDTO(imp)
	}
	return out, nil
}
