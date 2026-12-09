package application

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InvoiceParser reads the transactions of a credit-card invoice PDF.
//
// Problems with the file itself (unknown layout, unreadable PDF, too slow) are returned as
// domainerr.ErrValidation with a message for the user; any other error is internal.
type InvoiceParser interface {
	Parse(ctx context.Context, pdfPath string) ([]valueobject.InvoiceLine, error)
}
