package dto

// CreateBankAccountRequestDTO is the input of the CreateBankAccount use case.
type CreateBankAccountRequestDTO struct {
	BankCode   string `json:"bankCode" example:"nubank" validate:"required"`
	Nickname   string `json:"nickname" example:"Personal" maxLength:"60"`
	ClosingDay int    `json:"closingDay" example:"1" minimum:"1" maximum:"31" validate:"required"`
	DueDay     int    `json:"dueDay" example:"9" minimum:"1" maximum:"31" validate:"required"`
} //@name CreateBankAccountRequest
