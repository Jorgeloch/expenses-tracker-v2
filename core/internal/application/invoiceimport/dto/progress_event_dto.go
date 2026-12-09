package dto

// ProgressEventDTO is a status of an import, sent as the data of each `status` event of
// GET /imports/{id}/events. `final` is true for the last event of the stream.
type ProgressEventDTO struct {
	ExecutionID string  `json:"executionId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c10"`
	Status      string  `json:"status" enums:"QUEUED,EXTRACTING,PROCESSING,CONCLUDED,CONFIRMED,FAILED" example:"EXTRACTING"`
	Error       *string `json:"error,omitempty"`
	Final       bool    `json:"final" example:"false"`
} //@name InvoiceImportProgress
