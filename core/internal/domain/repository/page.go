package repository

// Page selects a slice of a listing: Limit rows after skipping Offset, in the listing's
// order. The zero Page (All) selects every row; internal callers that compute over a whole
// listing (the projection, the invoice reconciliation) use it.
type Page struct {
	Offset int
	Limit  int
}

// All is the Page of every row.
var All = Page{}

// IsAll reports whether the page selects every row.
func (p Page) IsAll() bool { return p.Limit <= 0 }

// Paged is one page of a listing and the number of rows of the whole listing.
type Paged[T any] struct {
	Items []T
	Total int64
}
