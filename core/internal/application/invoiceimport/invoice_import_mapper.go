package invoiceimport

import (
	"fmt"
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func toInvoiceImportDTO(imp entity.InvoiceImport) dto.InvoiceImportDTO {
	out := dto.InvoiceImportDTO{
		ID:            imp.ID.String(),
		BankAccountID: imp.BankAccountID.String(),
		FileName:      imp.FileName,
		Status:        string(imp.Status),
		Error:         optionalString(imp.Error),
		UploadedAt:    imp.UploadedAt.UTC().Format(time.RFC3339),
	}
	if imp.Competence != nil {
		c := imp.Competence.String()
		out.Competence = &c
	}
	if len(imp.Rows) == 0 {
		return out
	}
	out.Summary = &dto.InvoiceImportSummaryDTO{}
	out.Rows = []dto.InvoiceRowDTO{}
	for _, r := range imp.Rows {
		switch r.Match {
		case valueobject.Matched:
			out.Summary.Matched++
		case valueobject.Missing:
			out.Summary.Missing++
		case valueobject.UnknownCard:
			out.Summary.UnknownCard++
		case valueobject.Extra:
			out.Summary.Extra++
			out.Extras = append(out.Extras, toInvoiceRowDTO(r))
			continue
		}
		out.Rows = append(out.Rows, toInvoiceRowDTO(r))
	}
	return out
}

func toInvoiceRowDTO(r entity.InvoiceRow) dto.InvoiceRowDTO {
	out := dto.InvoiceRowDTO{
		Position:           r.Position,
		Date:               valueobject.FormatDate(r.Line.Date),
		Amount:             r.Line.Amount.String(),
		Description:        r.Line.Description,
		CardDigits:         optionalString(r.Line.CardDigits),
		Kind:               string(r.Line.Kind),
		Match:              string(r.Match),
		CardID:             application.FormatOptionalID(r.CardID),
		ExpenseID:          application.FormatOptionalID(r.MatchedExpenseID),
		RecurringExpenseID: application.FormatOptionalID(r.MatchedRecurringExpenseID),
	}
	if in := r.Line.Installment; in != nil {
		s := fmt.Sprintf("%d/%d", in.Number, in.Total)
		out.Installment = &s
	}
	return out
}

func toProgressEventDTO(e application.ProgressEvent) dto.ProgressEventDTO {
	return dto.ProgressEventDTO{
		ExecutionID: e.ImportID.String(),
		Status:      string(e.Status),
		Error:       optionalString(e.Error),
		Final:       e.Status.Final(),
	}
}

func progressOf(imp entity.InvoiceImport) application.ProgressEvent {
	return application.ProgressEvent{ImportID: imp.ID, Status: imp.Status, Error: imp.Error}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// userMessage is the part of a validation error meant for the user, without the category.
func userMessage(err error) string {
	return strings.TrimPrefix(err.Error(), domainerr.ErrValidation.Error()+": ")
}
