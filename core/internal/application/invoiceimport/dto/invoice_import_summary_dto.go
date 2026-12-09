package dto

// InvoiceImportSummaryDTO counts the preview rows by match status.
type InvoiceImportSummaryDTO struct {
	Matched     int `json:"matched" example:"12"`
	Missing     int `json:"missing" example:"30"`
	UnknownCard int `json:"unknownCard" example:"2"`
	Extra       int `json:"extra" example:"1"`
} //@name InvoiceImportSummary
