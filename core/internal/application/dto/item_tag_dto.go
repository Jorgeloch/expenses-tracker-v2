package dto

// ItemTagDTO is a tag on an item. `source` says whether the user set it (MANUAL) or a rule
// added it (RULE, with `ruleId`). `share` only appears on person tags of expenses.
type ItemTagDTO struct {
	TagID    string    `json:"tagId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c20"`
	Name     string    `json:"name" example:"Luiza"`
	Color    string    `json:"color,omitempty" example:"#1a2b3c"`
	IsPerson bool      `json:"isPerson" example:"true"`
	Source   string    `json:"source" enums:"MANUAL,RULE" example:"RULE"`
	RuleID   *string   `json:"ruleId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c21"`
	Share    *ShareDTO `json:"share,omitempty"`
} //@name ItemTag
