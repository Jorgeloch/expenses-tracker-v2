package entity

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

const (
	// MaxFileNameLength caps the stored name of an uploaded invoice.
	MaxFileNameLength = 255
	// MaxImportErrorLength caps the failure message of an import.
	MaxImportErrorLength = 500
)

// InvoiceImport is an uploaded credit-card invoice going through extraction and matching,
// and then the user's approval. See valueobject.ImportStatus for the stages.
type InvoiceImport struct {
	ID            valueobject.ID
	UserID        valueobject.ID
	BankAccountID valueobject.ID
	FileName      string
	Status        valueobject.ImportStatus
	// RequestedCompetence is the bill month sent with the upload, if any.
	RequestedCompetence *valueobject.YearMonth
	// Competence is the bill month the rows were matched against; set when CONCLUDED.
	Competence *valueobject.YearMonth
	// Error says why the import FAILED.
	Error      string
	UploadedAt time.Time
	// Rows is the preview; set when CONCLUDED.
	Rows []InvoiceRow
}

// NewInvoiceImport starts a QUEUED import of an invoice of the account.
func NewInvoiceImport(account BankAccount, fileName string, requested *valueobject.YearMonth, now time.Time) (InvoiceImport, error) {
	if account.ID.IsZero() {
		return InvoiceImport{}, domainerr.Validation("an invoice import needs a bank account")
	}
	name := strings.TrimSpace(filepath.Base(strings.ReplaceAll(fileName, `\`, "/")))
	if name == "" || name == "." || name == "/" {
		name = "invoice.pdf"
	}
	if r := []rune(name); len(r) > MaxFileNameLength {
		name = string(r[:MaxFileNameLength])
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return InvoiceImport{}, err
	}
	return InvoiceImport{
		ID:                  id,
		UserID:              account.UserID,
		BankAccountID:       account.ID,
		FileName:            name,
		Status:              valueobject.ImportQueued,
		RequestedCompetence: requested,
		UploadedAt:          now.UTC(),
	}, nil
}

// StartExtracting moves a QUEUED import to EXTRACTING.
func (i *InvoiceImport) StartExtracting() error {
	return i.move(valueobject.ImportQueued, valueobject.ImportExtracting)
}

// StartProcessing moves an EXTRACTING import to PROCESSING.
func (i *InvoiceImport) StartProcessing() error {
	return i.move(valueobject.ImportExtracting, valueobject.ImportProcessing)
}

// Conclude stores the preview of a PROCESSING import and moves it to CONCLUDED.
func (i *InvoiceImport) Conclude(competence valueobject.YearMonth, rows []InvoiceRow) error {
	if err := i.move(valueobject.ImportProcessing, valueobject.ImportConcluded); err != nil {
		return err
	}
	i.Competence = &competence
	i.Rows = rows
	return nil
}

// Fail moves an import that is still in progress to FAILED with a user-facing reason.
func (i *InvoiceImport) Fail(reason string) error {
	if !i.Status.InProgress() {
		return i.badTransition(valueobject.ImportFailed)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "the invoice couldn't be processed"
	}
	if r := []rune(reason); len(r) > MaxImportErrorLength {
		reason = string(r[:MaxImportErrorLength])
	}
	i.Status, i.Error = valueobject.ImportFailed, reason
	return nil
}

// Confirm approves a CONCLUDED preview, adding the rows at the given positions, and returns
// those rows. Every position must be an addable row (MISSING or UNKNOWN_CARD), at most
// once. An empty selection confirms the import without adding anything.
func (i *InvoiceImport) Confirm(positions []int) ([]InvoiceRow, error) {
	if i.Status != valueobject.ImportConcluded {
		if i.Status == valueobject.ImportConfirmed {
			return nil, fmt.Errorf("%w: the import was already confirmed", domainerr.ErrConflict)
		}
		return nil, i.badTransition(valueobject.ImportConfirmed)
	}
	byPosition := make(map[int]InvoiceRow, len(i.Rows))
	for _, r := range i.Rows {
		byPosition[r.Position] = r
	}
	seen := make(map[int]bool, len(positions))
	chosen := make([]InvoiceRow, 0, len(positions))
	for _, p := range positions {
		row, ok := byPosition[p]
		switch {
		case !ok:
			return nil, domainerr.Validation("row %d isn't in the preview", p)
		case seen[p]:
			return nil, domainerr.Validation("row %d was selected twice", p)
		case !row.Match.Addable():
			return nil, domainerr.Validation("row %d is %s and can't be added", p, row.Match)
		}
		seen[p] = true
		chosen = append(chosen, row)
	}
	i.Status = valueobject.ImportConfirmed
	return chosen, nil
}

func (i *InvoiceImport) move(from, to valueobject.ImportStatus) error {
	if i.Status != from {
		return i.badTransition(to)
	}
	i.Status = to
	return nil
}

func (i *InvoiceImport) badTransition(to valueobject.ImportStatus) error {
	if to == valueobject.ImportConfirmed {
		return fmt.Errorf("%w: the import is %s; only a CONCLUDED import can be confirmed", domainerr.ErrConflict, i.Status)
	}
	return fmt.Errorf("%w: an import can't go from %s to %s", domainerr.ErrConflict, i.Status, to)
}
