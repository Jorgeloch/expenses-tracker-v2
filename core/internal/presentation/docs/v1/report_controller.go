package v1

import "github.com/gin-gonic/gin"

// ReportController is the contract of the report endpoints.
type ReportController interface {
	// Tags returns the expense and income totals per tag.
	//
	//	@Summary		Totals per tag
	//	@Description	Every tag of the user, by name, with what was spent (`expenses`, refunds subtract) and received (`incomes`) in the months from `from` to `to` (the current month by default). Amounts are the full amounts of the items carrying the tag, not a person's share, and an item with several tags counts in each, so the totals don't add up to the projection. `to` can be at most the current month + 11.
	//	@Tags			reports
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			from		query		string	false	"First month (YYYY-MM), the current one by default"
	//	@Param			to			query		string	false	"Last month (YYYY-MM), the current one by default"
	//	@Param			page		query		int		false	"Page number (default 1)"	minimum(1)
	//	@Param			pageSize	query		int		false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success		200			{object}	shared.Response{data=shared.Page{items=[]dto.TagTotalDTO}}
	//	@Failure		401			{object}	shared.ErrorResponse
	//	@Failure		422			{object}	shared.ErrorResponse	"Invalid month or page, to before from, or to after the current month + 11"
	//	@Router			/reports/tags [get]
	Tags(c *gin.Context)
}
