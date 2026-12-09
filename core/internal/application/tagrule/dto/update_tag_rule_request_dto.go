package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// UpdateTagRuleRequestDTO is the input of the UpdateTagRule use case. Nil fields are kept;
// `conditions` and `actions` replace the whole value when present.
type UpdateTagRuleRequestDTO struct {
	// ID comes from the path.
	ID   string  `json:"-"`
	Name *string `json:"name" example:"Uber rides for Luiza" maxLength:"100"`
	// Priority orders the rules: a lower number wins when two rules give the same tag; ties go to the older rule.
	Priority   *int                `json:"priority" example:"0" minimum:"0"`
	Enabled    *bool               `json:"enabled" example:"true"`
	AppliesTo  *string             `json:"appliesTo" enums:"EXPENSE,RECURRING_EXPENSE,INCOME,ANY" example:"ANY"`
	Conditions *RuleConditionsDTO  `json:"conditions"`
	Actions    *[]appdto.TagRefDTO `json:"actions"`
} //@name UpdateTagRuleRequest
