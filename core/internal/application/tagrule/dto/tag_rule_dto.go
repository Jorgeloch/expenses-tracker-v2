package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// TagRuleDTO is a rule that gives tags to the items it matches when they are created, in
// the invoice import preview and when the rules are applied. Disabling a rule keeps the
// tags it gave until the next apply removes them; deleting it keeps them for good as
// manual tags.
type TagRuleDTO struct {
	ID   string `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c21"`
	Name string `json:"name" example:"Uber rides for Luiza"`
	// Priority: a lower number wins when two rules give the same tag; ties go to the older rule.
	Priority   int                `json:"priority" example:"0"`
	Enabled    bool               `json:"enabled" example:"true"`
	AppliesTo  string             `json:"appliesTo" enums:"EXPENSE,RECURRING_EXPENSE,INCOME,ANY" example:"ANY"`
	Conditions RuleConditionsDTO  `json:"conditions"`
	Actions    []appdto.TagRefDTO `json:"actions"`
} //@name TagRule
