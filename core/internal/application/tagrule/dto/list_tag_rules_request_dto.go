package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ListTagRulesRequestDTO is the input of the ListTagRules use case: the page from the
// query string.
type ListTagRulesRequestDTO struct {
	appdto.PageRequestDTO
}
