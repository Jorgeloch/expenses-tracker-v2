package invoiceimport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetInvoiceImport returns one of the user's imports: its status and, once ready, the
// preview. Clients that can't read the event stream poll it.
type GetInvoiceImport struct {
	Imports repository.IInvoiceImportRepository
}

// Execute loads the import.
func (uc GetInvoiceImport) Execute(ctx context.Context, id string) (dto.InvoiceImportDTO, error) {
	imp, err := findImport(ctx, uc.Imports, id)
	if err != nil {
		return dto.InvoiceImportDTO{}, err
	}
	return toInvoiceImportDTO(imp), nil
}
