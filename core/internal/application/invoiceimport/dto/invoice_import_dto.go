package dto

// InvoiceImportDTO is an invoice import. `rows`, `extras` and `summary` are set once the
// preview is ready (CONCLUDED and CONFIRMED); listings leave them out.
type InvoiceImportDTO struct {
	ID            string `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c10"`
	BankAccountID string `json:"bankAccountId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	FileName      string `json:"fileName" example:"Nubank_2026-11-08.pdf"`
	Status        string `json:"status" enums:"QUEUED,EXTRACTING,PROCESSING,CONCLUDED,CONFIRMED,FAILED" example:"CONCLUDED"`
	// Competence is the bill month the rows were matched against.
	Competence *string `json:"competence,omitempty" example:"2026-11"`
	// Error says why the import failed.
	Error      *string `json:"error,omitempty" example:"this invoice is from inter, but the bank account is at nubank"`
	UploadedAt string  `json:"uploadedAt" format:"date-time" example:"2026-12-08T14:03:00Z"`
	// Rows are the invoice's transactions, in its order.
	Rows []InvoiceRowDTO `json:"rows,omitempty"`
	// Extras are stored on this bill but missing from the invoice. They are never deleted.
	Extras  []InvoiceRowDTO          `json:"extras,omitempty"`
	Summary *InvoiceImportSummaryDTO `json:"summary,omitempty"`
} //@name InvoiceImport
