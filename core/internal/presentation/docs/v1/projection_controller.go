package v1

import "github.com/gin-gonic/gin"

// ProjectionController is the contract of the monthly projection endpoints.
type ProjectionController interface {
	// Get returns one page of the monthly projection.
	//
	//	@Summary		Get the monthly projection
	//	@Description	Income, expenses (net of refunds) and the balance carried over, month by month, with a breakdown. Without parameters it returns the current month. `from` is raised to the month of the first record and `to` is lowered to the current month + 11; long ranges come in pages of `limit` months, and `page.next` is the `from` of the next one. Past months are flagged PAST, the current one CURRENT, later ones FUTURE.
	//	@Tags			projection
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			from	query		string	false	"First month (YYYY-MM), the current one by default"
	//	@Param			to		query		string	false	"Last month (YYYY-MM), the current one by default"
	//	@Param			limit	query		int		false	"Months per page (default 12, at most 24)"	minimum(1)	maximum(24)
	//	@Success		200		{object}	shared.Response{data=dto.ProjectionDTO}
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Invalid month or limit, to before from, or from after the last month"
	//	@Router			/projection [get]
	Get(c *gin.Context)

	// Month returns one month with the items behind its numbers.
	//
	//	@Summary		Get a projected month with its items
	//	@Description	The month's summary plus every income, expense, installment and recurring occurrence that counts in it, ordered by date. Item amounts are signed as they affect the balance (incomes and refunds positive).
	//	@Tags			projection
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			month	path		string	true	"Month (YYYY-MM)"
	//	@Success		200		{object}	shared.Response{data=dto.ProjectionMonthDTO}
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Invalid month, or after the last month that can be projected"
	//	@Router			/projection/{month} [get]
	Month(c *gin.Context)
}
