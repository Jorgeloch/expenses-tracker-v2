package v1

import "github.com/gin-gonic/gin"

// RecurringExpenseController is the contract of the recurring expense endpoints. Recurring rules are stored,
// never their occurrences; changes "from a date on" split the series.
type RecurringExpenseController interface {
	// Create starts a recurring expense series.
	//
	//	@Summary		Create a recurring expense
	//	@Description	Optionally charged to a bank account bill (`bankAccountId`, and `cardId` of that account).
	//	@Tags			recurring-expenses
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			body	body		dto.CreateRecurringExpenseRequestDTO	true	"New recurring expense"
	//	@Success		201		{object}	shared.Response{data=dto.RecurringExpenseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse	"Unknown bank account or card"
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/recurring-expenses [post]
	Create(c *gin.Context)

	// List expands every recurring expense occurrence in a date range.
	//
	//	@Summary		List recurring expense occurrences
	//	@Description	The occurrences of every recurring expense active in the range. Overrides are applied and skipped occurrences left out. The range can't exceed 10 years.
	//	@Tags			recurring-expenses
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			from	query		string	true	"First date (YYYY-MM-DD)"	format(date)
	//	@Param			to		query		string	true	"Last date (YYYY-MM-DD)"	format(date)
	//	@Param		tags		query		string	false	"Only items with these tags (comma-separated tag IDs, at most 20)"
	//	@Param		tagMatch	query		string	false	"any (default) or all, lowercase; anything else is a 422"	Enums(any, all)
	//	@Param		page		query		int		false		"Page number (default 1)"		minimum(1)
	//	@Param		pageSize		query		int		false		"Items per page (default 20, at most 100)"		minimum(1)		maximum(100)
	//	@Success		200		{object}		shared.Response{data=shared.Page{items=[]dto.RecurringExpenseOccurrenceDTO}}
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Missing or invalid range"
	//	@Router			/recurring-expenses [get]
	List(c *gin.Context)

	// Get returns one recurring expense (one segment of a series).
	//
	//	@Summary	Get a recurring expense
	//	@Tags		recurring-expenses
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Recurring expense ID"
	//	@Success	200	{object}	shared.Response{data=dto.RecurringExpenseDTO}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/recurring-expenses/{id} [get]
	Get(c *gin.Context)

	// Series returns every segment of the series, oldest first.
	//
	//	@Summary	Get the history of a series
	//	@Tags		recurring-expenses
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"ID of any segment of the series"
	//	@Param	page	query	int	false	"Page number (default 1)"	minimum(1)
	//	@Param	pageSize	query	int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200	{object}	shared.Response{data=shared.Page{items=[]dto.RecurringExpenseDTO}}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/recurring-expenses/{id}/series [get]
	Series(c *gin.Context)

	// Update changes a recurring expense in place or from a date on.
	//
	//	@Summary		Update a recurring expense
	//	@Description	With `from`, the series is split: this segment ends the day before and a new segment (returned) starts with the changes; overrides on or after `from` move to it. Without `from` the change is in place, allowed only before the series starts. Omitted fields are kept.
	//	@Tags			recurring-expenses
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string						true	"Recurring expense ID"
	//	@Param			from	query		string						false	"Change from this date on (YYYY-MM-DD)"	format(date)
	//	@Param			body	body		dto.UpdateRecurringExpenseRequestDTO	true	"Fields to change"
	//	@Success		200		{object}	shared.Response{data=dto.RecurringExpenseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/recurring-expenses/{id} [patch]
	Update(c *gin.Context)

	// Stop ends a series on a date, keeping its past.
	//
	//	@Summary	Stop a series
	//	@Tags		recurring-expenses
	//	@Accept		json
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id		path		string					true	"Recurring expense ID"
	//	@Param		body	body		dto.StopRecurringExpenseRequestDTO	true	"Last day of the series"
	//	@Success	200		{object}	shared.Response{data=dto.RecurringExpenseDTO}
	//	@Failure	400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401		{object}	shared.ErrorResponse
	//	@Failure	404		{object}	shared.ErrorResponse
	//	@Failure	422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/recurring-expenses/{id}/stop [post]
	Stop(c *gin.Context)

	// Delete soft-deletes the whole series and its overrides.
	//
	//	@Summary	Delete a recurring expense
	//	@Tags		recurring-expenses
	//	@Security	BearerAuth
	//	@Param		id	path	string	true	"ID of the recurring expense or of any segment of its series"
	//	@Success	204
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/recurring-expenses/{id} [delete]
	Delete(c *gin.Context)

	// SetOccurrence overrides one occurrence: a new amount, or skipped.
	//
	//	@Summary	Override one occurrence
	//	@Tags		recurring-expenses
	//	@Accept		json
	//	@Security	BearerAuth
	//	@Param		id		path	string								true	"Recurring expense ID"
	//	@Param		date	path	string								true	"Occurrence date (YYYY-MM-DD)"	format(date)
	//	@Param		body	body	dto.SetRecurringExpenseOccurrenceRequestDTO	true	"Either amount or skipped"
	//	@Success	204
	//	@Failure	400	{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Failure	422	{object}	shared.ErrorResponse	"Not an occurrence, or invalid override"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/recurring-expenses/{id}/occurrences/{date} [put]
	SetOccurrence(c *gin.Context)

	// ClearOccurrence removes the override of one occurrence.
	//
	//	@Summary	Remove an occurrence override
	//	@Tags		recurring-expenses
	//	@Security	BearerAuth
	//	@Param		id		path	string	true	"Recurring expense ID"
	//	@Param		date	path	string	true	"Occurrence date (YYYY-MM-DD)"	format(date)
	//	@Success	204
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse	"Unknown recurring expense or no override on that date"
	//	@Router		/recurring-expenses/{id}/occurrences/{date} [delete]
	ClearOccurrence(c *gin.Context)

	// SetTags replaces the tags of a recurring expense's series.
	//
	//	@Summary		Set the tags of a recurring expense's series
	//	@Description	Replaces the tags with exactly the given ones; send [] to clear. Tags left out are dismissed, so the rules won't add them back. Shares are measured against the latest amount of the series.
	//	@Tags			recurring-expenses
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string						true	"Recurring expense ID"
	//	@Param			body	body		dto.SetItemTagsRequestDTO	true	"The tags"
	//	@Success		200		{object}	shared.Response{data=dto.RecurringExpenseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Unknown tag, duplicate, or a share that does not fit"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/recurring-expenses/{id}/tags [put]
	SetTags(c *gin.Context)
}
