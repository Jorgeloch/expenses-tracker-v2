package invoiceimport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListInvoiceImports returns the user's imports, newest first, without their previews.
type ListInvoiceImports struct {
	Imports repository.IInvoiceImportRepository
}

// Execute lists the imports.
func (uc ListInvoiceImports) Execute(ctx context.Context, in dto.ListInvoiceImportsRequestDTO) (appdto.PageDTO[dto.InvoiceImportDTO], error) {
	var none appdto.PageDTO[dto.InvoiceImportDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	imports, err := uc.Imports.ListByUser(ctx, userID, page.Repository())
	if err != nil {
		return none, err
	}
	return application.MapPage(imports, page, func(imp entity.InvoiceImport) dto.InvoiceImportDTO {
		imp.Rows = nil
		return toInvoiceImportDTO(imp)
	}), nil
}
