package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListTagsRequestDTO is the input of the ListTags use case, read from the query string.
type ListTagsRequestDTO struct {
	// Person keeps only person tags ("true") or only normal ones ("false").
	Person string `form:"person"`
	appdto.PageRequestDTO
}
