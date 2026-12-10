package v1

import "github.com/gin-gonic/gin"

// ExpenseController is the contract of the one-off expense endpoints.
type ExpenseController interface {
	// Create records an expense; credit ones get their installments.
	//
	//	@Summary		Create an expense
	//	@Description	CREDIT expenses need bankAccountId (cardId and installments are optional) and are split into installments starting on the bill the date falls in. CASH expenses have none of the three.
	//	@Tags			expenses
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			body	body		dto.CreateExpenseRequestDTO	true	"New expense"
	//	@Success		201		{object}	shared.Response{data=dto.ExpenseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse	"Unknown bank account or card"
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/expenses [post]
	Create(c *gin.Context)

	// List returns the user's expenses, newest first.
	//
	//	@Summary	List expenses
	//	@Tags		expenses
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		from			query		string	false	"First purchase date (YYYY-MM-DD)"	format(date)
	//	@Param		to				query		string	false	"Last purchase date (YYYY-MM-DD)"	format(date)
	//	@Param		bankAccountId	query		string	false	"Only expenses charged to this bank account"
	//	@Param		tags		query		string	false	"Only items with these tags (comma-separated tag IDs, at most 20)"
	//	@Param		tagMatch	query		string	false	"any (default) or all, lowercase; anything else is a 422"	Enums(any, all)
	//	@Param	page	query				int				false				"Page number (default 1)"				minimum(1)
	//	@Param	pageSize	query				int				false				"Items per page (default 20, at most 100)"				minimum(1)				maximum(100)
	//	@Success	200				{object}				shared.Response{data=shared.Page{items=[]dto.ExpenseDTO}}
	//	@Failure	401				{object}	shared.ErrorResponse
	//	@Failure	422				{object}	shared.ErrorResponse	"Invalid date"
	//	@Router		/expenses [get]
	List(c *gin.Context)

	// Get returns one expense with its installments.
	//
	//	@Summary	Get an expense
	//	@Tags		expenses
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Expense ID"
	//	@Success	200	{object}	shared.Response{data=dto.ExpenseDTO}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/expenses/{id} [get]
	Get(c *gin.Context)

	// Delete soft-deletes an expense and its installments.
	//
	//	@Summary	Delete an expense
	//	@Tags		expenses
	//	@Security	BearerAuth
	//	@Param		id	path	string	true	"Expense ID"
	//	@Success	204
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/expenses/{id} [delete]
	Delete(c *gin.Context)

	// SetTags replaces the tags of an expense.
	//
	//	@Summary		Set the tags of an expense
	//	@Description	Replaces the tags with exactly the given ones; send [] to clear. Tags left out are dismissed, so the rules won't add them back. Person tags may carry a share of the amount.
	//	@Tags			expenses
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string						true	"Expense ID"
	//	@Param			body	body		dto.SetItemTagsRequestDTO	true	"The tags"
	//	@Success		200		{object}	shared.Response{data=dto.ExpenseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Unknown tag, duplicate, or a share that does not fit"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/expenses/{id}/tags [put]
	SetTags(c *gin.Context)
}
