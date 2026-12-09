package dto

// InstallmentDTO is one monthly part of a credit expense, charged on the bill of
// `competence`.
type InstallmentDTO struct {
	Number     int    `json:"number" example:"1"`
	Total      int    `json:"total" example:"3"`
	Amount     string `json:"amount" example:"33.34"`
	Competence string `json:"competence" example:"2026-12"`
} //@name Installment
