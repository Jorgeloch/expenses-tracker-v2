package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// CreateTagRuleRequestDTO is the input of the CreateTagRule use case. Defaults: enabled,
// appliesTo ANY, priority 0 (a lower number wins when two rules give the same tag).
type CreateTagRuleRequestDTO struct {
	Name string `json:"name" example:"Uber rides for Luiza" maxLength:"100" validate:"required"`
	// Priority orders the rules: a lower number wins when two rules give the same tag; ties go to the older rule.
	Priority   *int               `json:"priority" example:"0" minimum:"0"`
	Enabled    *bool              `json:"enabled" example:"true"`
	AppliesTo  string             `json:"appliesTo" enums:"EXPENSE,RECURRING_EXPENSE,INCOME,ANY" example:"ANY"`
	Conditions *RuleConditionsDTO `json:"conditions" validate:"required"`
	Actions    []appdto.TagRefDTO `json:"actions" validate:"required"`
} //@name CreateTagRuleRequest
