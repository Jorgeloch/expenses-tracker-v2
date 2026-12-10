package dto

// DescriptionConditionDTO compares an item's description with a value, ignoring case,
// accents, spaces and punctuation ("uber" matches "DL *UberRides").
type DescriptionConditionDTO struct {
	Op    string `json:"op" enums:"CONTAINS,STARTS_WITH,EQUALS" example:"CONTAINS" validate:"required"`
	Value string `json:"value" example:"uber" maxLength:"100" validate:"required"`
} //@name DescriptionCondition
