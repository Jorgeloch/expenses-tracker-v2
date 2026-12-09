package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// GetTagReportRequestDTO is the input of the GetTagReport use case, read from the query
// string. Both months default to the current one.
type GetTagReportRequestDTO struct {
	// From is the first month (YYYY-MM).
	From string `form:"from"`
	// To is the last month (YYYY-MM), at most 11 months after the current one.
	To string `form:"to"`
	appdto.PageRequestDTO
}
