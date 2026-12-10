package dto

// BankDTO is a supported bank. Code identifies it in bank accounts and invoice files.
type BankDTO struct {
	Code string `json:"code" example:"nubank"`
	Name string `json:"name" example:"Nubank"`
} //@name Bank
