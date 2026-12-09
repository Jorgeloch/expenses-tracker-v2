package dto

// TagRefDTO gives an item a tag, with an optional share for a person tag on an expense.
type TagRefDTO struct {
	TagID string    `json:"tagId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c20" validate:"required"`
	Share *ShareDTO `json:"share,omitempty"`
} //@name TagRef
