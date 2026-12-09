package dto

// CreateCardRequestDTO is the input of the CreateCard use case.
type CreateCardRequestDTO struct {
	// BankAccountID comes from the path.
	BankAccountID string `json:"-"`
	LastDigits    string `json:"lastDigits" example:"9420" minLength:"4" maxLength:"4" validate:"required"`
	Nickname      string `json:"nickname" example:"Virtual" maxLength:"60"`
} //@name CreateCardRequest
