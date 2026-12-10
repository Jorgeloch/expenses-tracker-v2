package v1

import "github.com/gin-gonic/gin"

// IncomeController is the contract of the income endpoints. Recurring rules are stored,
// never their occurrences; changes "from a date on" split the series.
type IncomeController interface {
	// Create records a standalone income or starts a recurring series.
	//
	//	@Summary		Create an income
	//	@Description	Standalone: `recurring: false` with `date`. Recurring: `recurring: true` with `recurrence` (WEEKLY, MONTHLY or YEARLY, every `interval` units from `start`).
	//	@Tags			incomes
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			body	body		dto.CreateIncomeRequestDTO	true	"New income"
	//	@Success		201		{object}	shared.Response{data=dto.IncomeDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/incomes [post]
	Create(c *gin.Context)

	// List expands every income occurrence in a date range.
	//
	//	@Summary		List income occurrences
	//	@Description	Standalone incomes dated in the range plus the occurrences of recurring ones. Overrides are applied and skipped occurrences left out. The range can't exceed 10 years.
	//	@Tags			incomes
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			from	query		string	true	"First date (YYYY-MM-DD)"	format(date)
	//	@Param			to		query		string	true	"Last date (YYYY-MM-DD)"	format(date)
	//	@Param		tags		query		string	false	"Only items with these tags (comma-separated tag IDs, at most 20)"
	//	@Param		tagMatch	query		string	false	"any (default) or all, lowercase; anything else is a 422"	Enums(any, all)
	//	@Param		page		query		int		false		"Page number (default 1)"		minimum(1)
	//	@Param		pageSize		query		int		false		"Items per page (default 20, at most 100)"		minimum(1)		maximum(100)
	//	@Success		200		{object}		shared.Response{data=shared.Page{items=[]dto.IncomeOccurrenceDTO}}
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Missing or invalid range"
	//	@Router			/incomes [get]
	List(c *gin.Context)

	// Get returns one income (one segment of a series).
	//
	//	@Summary	Get an income
	//	@Tags		incomes
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Income ID"
	//	@Success	200	{object}	shared.Response{data=dto.IncomeDTO}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/incomes/{id} [get]
	Get(c *gin.Context)

	// Series returns every segment of the series, oldest first.
	//
	//	@Summary	Get the history of a series
	//	@Tags		incomes
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"ID of any segment of the series"
	//	@Param	page	query	int	false	"Page number (default 1)"	minimum(1)
	//	@Param	pageSize	query	int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200	{object}	shared.Response{data=shared.Page{items=[]dto.IncomeDTO}}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/incomes/{id}/series [get]
	Series(c *gin.Context)

	// Update changes an income in place or from a date on.
	//
	//	@Summary		Update an income
	//	@Description	With `from`, the series is split: this segment ends the day before and a new segment (returned) starts with the changes; overrides on or after `from` move to it. Without `from` the change is in place, allowed only for a standalone income or a series that has not started yet. Omitted fields are kept.
	//	@Tags			incomes
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string						true	"Income ID"
	//	@Param			from	query		string						false	"Change from this date on (YYYY-MM-DD)"	format(date)
	//	@Param			body	body		dto.UpdateIncomeRequestDTO	true	"Fields to change"
	//	@Success		200		{object}	shared.Response{data=dto.IncomeDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/incomes/{id} [patch]
	Update(c *gin.Context)

	// Stop ends a series on a date, keeping its past.
	//
	//	@Summary	Stop a series
	//	@Tags		incomes
	//	@Accept		json
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id		path		string					true	"Income ID"
	//	@Param		body	body		dto.StopIncomeRequestDTO	true	"Last day of the series"
	//	@Success	200		{object}	shared.Response{data=dto.IncomeDTO}
	//	@Failure	400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401		{object}	shared.ErrorResponse
	//	@Failure	404		{object}	shared.ErrorResponse
	//	@Failure	422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/incomes/{id}/stop [post]
	Stop(c *gin.Context)

	// Delete soft-deletes an income; for a recurring one, the whole series and its overrides.
	//
	//	@Summary	Delete an income
	//	@Tags		incomes
	//	@Security	BearerAuth
	//	@Param		id	path	string	true	"ID of the income or of any segment of its series"
	//	@Success	204
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/incomes/{id} [delete]
	Delete(c *gin.Context)

	// SetOccurrence overrides one occurrence: a new amount, or skipped.
	//
	//	@Summary	Override one occurrence
	//	@Tags		incomes
	//	@Accept		json
	//	@Security	BearerAuth
	//	@Param		id		path	string								true	"Income ID"
	//	@Param		date	path	string								true	"Occurrence date (YYYY-MM-DD)"	format(date)
	//	@Param		body	body	dto.SetIncomeOccurrenceRequestDTO	true	"Either amount or skipped"
	//	@Success	204
	//	@Failure	400	{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Failure	422	{object}	shared.ErrorResponse	"Not an occurrence, or invalid override"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/incomes/{id}/occurrences/{date} [put]
	SetOccurrence(c *gin.Context)

	// ClearOccurrence removes the override of one occurrence.
	//
	//	@Summary	Remove an occurrence override
	//	@Tags		incomes
	//	@Security	BearerAuth
	//	@Param		id		path	string	true	"Income ID"
	//	@Param		date	path	string	true	"Occurrence date (YYYY-MM-DD)"	format(date)
	//	@Success	204
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse	"Unknown income or no override on that date"
	//	@Router		/incomes/{id}/occurrences/{date} [delete]
	ClearOccurrence(c *gin.Context)

	// SetTags replaces the tags of an income series.
	//
	//	@Summary		Set the tags of an income series
	//	@Description	Replaces the tags with exactly the given ones; send [] to clear. Tags left out are dismissed, so the rules won't add them back. Shares are not allowed on incomes.
	//	@Tags			incomes
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string						true	"Income ID"
	//	@Param			body	body		dto.SetItemTagsRequestDTO	true	"The tags"
	//	@Success		200		{object}	shared.Response{data=dto.IncomeDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Unknown tag, duplicate, or a share that does not fit"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/incomes/{id}/tags [put]
	SetTags(c *gin.Context)
}
