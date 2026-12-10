package dto

// ApplyTagRulesResponseDTO counts the rule tags that were added, whose rule or share
// changed, and that were removed because no rule gives them any more.
type ApplyTagRulesResponseDTO struct {
	Added   int `json:"added" example:"12"`
	Updated int `json:"updated" example:"1"`
	Removed int `json:"removed" example:"0"`
} //@name ApplyTagRulesResponse
