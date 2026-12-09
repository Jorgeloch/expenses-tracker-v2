package dto

// ConfirmInvoiceImportRequestDTO approves a preview. `rows` are the MISSING and
// UNKNOWN_CARD rows to add, by `position`; at least one is required (an empty list is a 422).
type ConfirmInvoiceImportRequestDTO struct {
	ID   string                 `json:"-"`
	Rows []ConfirmInvoiceRowDTO `json:"rows" validate:"required"`
} //@name ConfirmInvoiceImportRequest
