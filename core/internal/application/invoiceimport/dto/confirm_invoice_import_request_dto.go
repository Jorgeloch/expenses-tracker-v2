package dto

// ConfirmInvoiceImportRequestDTO approves a preview. `rows` are the positions of the
// MISSING and UNKNOWN_CARD rows to add; an empty list adds nothing.
type ConfirmInvoiceImportRequestDTO struct {
	ID   string `json:"-"`
	Rows []int  `json:"rows" validate:"required" example:"0,1,4"`
} //@name ConfirmInvoiceImportRequest
