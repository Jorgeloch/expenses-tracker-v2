package shared

// Page is the OpenAPI shape of a listing's data (application dto.PageDTO, which is generic
// and swag can't reference). Annotations compose the items in:
//
//	{object} shared.Response{data=shared.Page{items=[]dto.ExpenseDTO}}
//
// TestPageSchemaMatchesPageDTO keeps both in sync.
type Page struct {
	Items      []any `json:"items"`
	Page       int   `json:"page" example:"1"`
	PageSize   int   `json:"pageSize" example:"20"`
	TotalItems int64 `json:"totalItems" example:"57"`
	TotalPages int   `json:"totalPages" example:"3"`
} //@name Page
