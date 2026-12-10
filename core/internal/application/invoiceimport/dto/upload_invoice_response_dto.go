package dto

// UploadInvoiceResponseDTO is the receipt of an upload. Follow the processing at
// GET /imports/{executionId}/events or poll GET /imports/{executionId}.
type UploadInvoiceResponseDTO struct {
	ExecutionID string `json:"executionId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c10"`
	Status      string `json:"status" enums:"QUEUED,FAILED" example:"QUEUED"`
} //@name InvoiceUpload
