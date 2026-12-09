package dto

// TagDTO is a free-form label. A person tag stands for someone who can owe money.
type TagDTO struct {
	ID       string `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c20"`
	Name     string `json:"name" example:"Luiza"`
	Color    string `json:"color,omitempty" example:"#1a2b3c"`
	IsPerson bool   `json:"isPerson" example:"true"`
} //@name Tag
