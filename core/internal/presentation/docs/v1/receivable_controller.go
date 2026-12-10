package v1

import "github.com/gin-gonic/gin"

// ReceivableController is the contract of the "who owes me" endpoints. Only person tags have
// receivables; they are computed from the expenses and recurring expenses tagged with the
// person (and their share) and from the incomes tagged with them, which are repayments.
type ReceivableController interface {
	// List returns what each person tag owes.
	//
	//	@Summary		List what people owe me
	//	@Description	One entry per person tag, by name, with zeros when nothing is owed. `due` is the person's part of what was already charged: installments and occurrences on a bill count once the bill's month has come, other expenses once their date has come. `upcoming` is their part of what is still to be charged: every remaining installment, but recurring expenses only up to the current month + 11. `repaid` sums the incomes tagged with them that are already received (future ones are listed as EXPECTED in the lines). `balance` = due - repaid, negative when they paid ahead. The projection is not affected: an expense paid for someone still leaves the account and the repayment is an income.
	//	@Tags			receivables
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			page		query		int	false	"Page number (default 1)"	minimum(1)
	//	@Param			pageSize	query		int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success		200			{object}	shared.Response{data=shared.Page{items=[]dto.ReceivableDTO}}
	//	@Failure		401			{object}	shared.ErrorResponse
	//	@Failure		422			{object}	shared.ErrorResponse
	//	@Router			/receivables [get]
	List(c *gin.Context)

	// Lines returns the lines behind one person's receivable.
	//
	//	@Summary		List the lines of what a person owes me
	//	@Description	Newest first (month, then date). Owed lines are DUE or UPCOMING and carry the person's part (`amount`, negative for refunds) next to the full installment or occurrence (`itemAmount`) and the share used; repayments are RECEIVED, or EXPECTED when dated in the future. `from`/`to` filter by the line's month (the bill month for items on a bill).
	//	@Tags			receivables
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			tagId		path		string	true	"Person tag ID"
	//	@Param			from		query		string	false	"First month (YYYY-MM)"
	//	@Param			to			query		string	false	"Last month (YYYY-MM)"
	//	@Param			status		query		string	false	"Only lines with this status"	Enums(DUE, UPCOMING, RECEIVED, EXPECTED)
	//	@Param			page		query		int		false	"Page number (default 1)"	minimum(1)
	//	@Param			pageSize	query		int		false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success		200			{object}	shared.Response{data=shared.Page{items=[]dto.ReceivableLineDTO}}
	//	@Failure		401			{object}	shared.ErrorResponse
	//	@Failure		404			{object}	shared.ErrorResponse	"Unknown tag, another user's, or not a person tag"
	//	@Failure		422			{object}	shared.ErrorResponse	"Invalid month, to before from, invalid status or page"
	//	@Router			/receivables/{tagId} [get]
	Lines(c *gin.Context)
}
