package dto

import "io"

// UploadInvoiceRequestDTO is an uploaded invoice PDF. It comes from a multipart form, not
// from JSON.
type UploadInvoiceRequestDTO struct {
	BankAccountID string `json:"-"`
	// Competence is the bill month (YYYY-MM); empty means "work it out from the rows".
	Competence string    `json:"-"`
	FileName   string    `json:"-"`
	File       io.Reader `json:"-"`
}
