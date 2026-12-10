package dto

// TagFilterRequestDTO filters a listing by tags, read from the query string: `tags` is a
// comma-separated list of tag IDs, and `tagMatch` says whether an item needs any of them
// (default) or all of them. Embed it in a listing's request DTO.
type TagFilterRequestDTO struct {
	Tags     string `form:"tags"`
	TagMatch string `form:"tagMatch"`
}
