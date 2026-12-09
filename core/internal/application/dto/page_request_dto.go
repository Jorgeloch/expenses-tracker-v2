package dto

// PageRequestDTO selects a page of a listing, read from the query string. Embed it in a
// listing's request DTO.
type PageRequestDTO struct {
	// Page is the page number, from 1 (default 1).
	Page int `form:"page"`
	// PageSize is how many items a page has (default 20, at most 100).
	PageSize int `form:"pageSize"`
}
