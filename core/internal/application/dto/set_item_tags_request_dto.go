package dto

// SetItemTagsRequestDTO replaces the tags of an expense, income or recurring expense
// series. Rule tags left out are removed for good: applying the rules won't add them back.
type SetItemTagsRequestDTO struct {
	ID   string      `json:"-"`
	Tags []TagRefDTO `json:"tags" validate:"required"`
} //@name SetItemTagsRequest
