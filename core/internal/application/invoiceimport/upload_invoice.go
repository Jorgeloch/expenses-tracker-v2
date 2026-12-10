package invoiceimport

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// DefaultMaxUploadBytes is the largest invoice PDF accepted when MaxBytes isn't set.
const DefaultMaxUploadBytes = 10 << 20

// pdfMagic is how every PDF file starts.
const pdfMagic = "%PDF-"

// UploadInvoice stores an invoice PDF of one of the user's bank accounts and queues it for
// processing. It returns at once with the import's ID (the execution ID); the progress is
// published to the hub and saved with the import.
type UploadInvoice struct {
	Accounts repository.IBankAccountRepository
	Imports  repository.IInvoiceImportRepository
	Files    application.FileStore
	Queue    application.JobQueue
	Hub      application.ProgressHub
	Process  ProcessInvoiceImport
	Clock    application.Clock
	// MaxBytes caps the file size; 0 means DefaultMaxUploadBytes.
	MaxBytes int64
}

// Execute validates and stores the file, and queues the import.
func (uc UploadInvoice) Execute(ctx context.Context, in dto.UploadInvoiceRequestDTO) (dto.UploadInvoiceResponseDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.UploadInvoiceResponseDTO{}, err
	}
	accountID, err := application.ParseResourceID(in.BankAccountID, "bank account")
	if err != nil {
		return dto.UploadInvoiceResponseDTO{}, err
	}
	account, err := uc.Accounts.FindByID(ctx, userID, accountID)
	if err != nil {
		return dto.UploadInvoiceResponseDTO{}, err
	}
	var requested *valueobject.YearMonth
	if in.Competence != "" {
		c, err := valueobject.ParseYearMonth(in.Competence)
		if err != nil {
			return dto.UploadInvoiceResponseDTO{}, err
		}
		requested = &c
	}
	if in.File == nil {
		return dto.UploadInvoiceResponseDTO{}, domainerr.Validation("send the invoice PDF in the `file` field")
	}
	file := bufio.NewReader(in.File)
	if head, _ := file.Peek(len(pdfMagic)); string(head) != pdfMagic {
		return dto.UploadInvoiceResponseDTO{}, domainerr.Validation("the file isn't a PDF")
	}

	imp, err := entity.NewInvoiceImport(account, in.FileName, requested, uc.now())
	if err != nil {
		return dto.UploadInvoiceResponseDTO{}, err
	}
	path, err := uc.Files.SaveTemp(file, uc.MaxUploadBytes())
	if err != nil {
		return dto.UploadInvoiceResponseDTO{}, err
	}
	if err := uc.Imports.Create(ctx, imp); err != nil {
		uc.Files.Remove(path)
		return dto.UploadInvoiceResponseDTO{}, err
	}

	err = uc.Queue.Submit(func(jobCtx context.Context) { uc.Process.Execute(jobCtx, userID, imp.ID, path) })
	if err != nil {
		uc.Files.Remove(path)
		reason := "the invoice couldn't be queued"
		if errors.Is(err, application.ErrQueueFull) {
			reason = "too many invoices were being processed; upload it again in a few minutes"
		}
		if ferr := imp.Fail(reason); ferr == nil {
			if uerr := uc.Imports.Update(ctx, imp); uerr != nil {
				slog.ErrorContext(ctx, "saving a rejected invoice import", "import", imp.ID.String(), "error", uerr)
			}
		}
		return dto.UploadInvoiceResponseDTO{}, err
	}
	return dto.UploadInvoiceResponseDTO{ExecutionID: imp.ID.String(), Status: string(imp.Status)}, nil
}

// MaxUploadBytes is the largest file accepted.
func (uc UploadInvoice) MaxUploadBytes() int64 {
	if uc.MaxBytes > 0 {
		return uc.MaxBytes
	}
	return DefaultMaxUploadBytes
}

func (uc UploadInvoice) now() time.Time {
	if uc.Clock != nil {
		return uc.Clock()
	}
	return time.Now()
}
