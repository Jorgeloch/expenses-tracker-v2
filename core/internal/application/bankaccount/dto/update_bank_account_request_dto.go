package dto

// UpdateBankAccountRequestDTO is the input of the UpdateBankAccount use case. Nil fields
// are kept. The bank itself can't change.
type UpdateBankAccountRequestDTO struct {
	// ID comes from the path.
	ID         string  `json:"-"`
	Nickname   *string `json:"nickname" example:"Business" maxLength:"60"`
	ClosingDay *int    `json:"closingDay" example:"3" minimum:"1" maximum:"31"`
	DueDay     *int    `json:"dueDay" example:"10" minimum:"1" maximum:"31"`
} //@name UpdateBankAccountRequest
