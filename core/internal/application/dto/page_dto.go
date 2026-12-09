package dto

// PageDTO is one page of a listing. A page past the end has no items and the right totals.
type PageDTO[T any] struct {
	Items      []T   `json:"items"`
	Page       int   `json:"page" example:"1"`
	PageSize   int   `json:"pageSize" example:"20"`
	TotalItems int64 `json:"totalItems" example:"57"`
	TotalPages int   `json:"totalPages" example:"3"`
}
