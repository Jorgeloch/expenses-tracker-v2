package dto

// RuleConditionsDTO say which items a rule matches; every condition given must hold and at
// least one is required. A `cardId` alone implies the card's bank account.
type RuleConditionsDTO struct {
	BankAccountID *string                  `json:"bankAccountId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID        *string                  `json:"cardId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	Description   *DescriptionConditionDTO `json:"description,omitempty"`
} //@name RuleConditions
