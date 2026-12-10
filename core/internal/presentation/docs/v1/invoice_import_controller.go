package v1

import "github.com/gin-gonic/gin"

// InvoiceImportController is the contract of the invoice import endpoints.
//
// An upload is processed in the background: QUEUED → EXTRACTING (the PDF is parsed) →
// PROCESSING (the rows are matched against the stored transactions) → CONCLUDED (the preview
// is ready), or FAILED. The user then confirms the rows to add (CONFIRMED).
type InvoiceImportController interface {
	// Upload queues an invoice PDF of a bank account for processing.
	//
	//	@Summary		Upload an invoice
	//	@Description	Queues the PDF and returns at once with the execution ID. Follow the progress at /imports/{executionId}/events (Server-Sent Events) or poll /imports/{executionId}. When competence is left out, the bill month is worked out from the purchase dates.
	//	@Tags			imports
	//	@Accept			multipart/form-data
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id			path		string	true	"Bank account ID"
	//	@Param			file		formData	file	true	"Invoice PDF"
	//	@Param			competence	formData	string	false	"Bill month (YYYY-MM)"
	//	@Success		202			{object}	shared.Response{data=dto.UploadInvoiceResponseDTO}
	//	@Header			202			{string}	Location	"URL of the import"
	//	@Failure		401			{object}	shared.ErrorResponse
	//	@Failure		404			{object}	shared.ErrorResponse	"Unknown bank account"
	//	@Failure		422			{object}	shared.ErrorResponse	"Missing file, not a PDF, too large or invalid competence"
	//	@Failure		503			{object}	shared.ErrorResponse	"The queue is full; retry later"
	//	@Router			/bank-accounts/{id}/invoices [post]
	Upload(c *gin.Context)

	// List returns the user's imports, newest first, without their previews.
	//
	//	@Summary	List invoice imports
	//	@Tags		imports
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param	page	query	int	false	"Page number (default 1)"	minimum(1)
	//	@Param	pageSize	query	int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200	{object}	shared.Response{data=shared.Page{items=[]dto.InvoiceImportDTO}}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Router		/imports [get]
	List(c *gin.Context)

	// Get returns an import and, once CONCLUDED, its preview.
	//
	//	@Summary	Get an invoice import
	//	@Tags		imports
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Execution ID"
	//	@Success	200	{object}	shared.Response{data=dto.InvoiceImportDTO}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/imports/{id} [get]
	Get(c *gin.Context)

	// Events streams the progress of an import.
	//
	//	@Summary		Follow an invoice import
	//	@Description	Server-Sent Events stream. The first `status` event is the current status; one more is sent per change, and the stream ends after the final one (CONCLUDED, FAILED or CONFIRMED, with `final: true`). Comment lines are sent every 15s to keep the connection open. Send the token in the Authorization header (read the stream with fetch; the browser's EventSource can't send headers).
	//	@Tags			imports
	//	@Produce		text/event-stream
	//	@Security		BearerAuth
	//	@Param			id	path		string					true	"Execution ID"
	//	@Success		200	{object}	dto.ProgressEventDTO	"The data of each `status` event"
	//	@Failure		401	{object}	shared.ErrorResponse
	//	@Failure		404	{object}	shared.ErrorResponse
	//	@Router			/imports/{id}/events [get]
	Events(c *gin.Context)

	// Confirm adds the chosen rows of a CONCLUDED preview.
	//
	//	@Summary		Confirm an invoice import
	//	@Description	At least one row is required. Adds the MISSING and UNKNOWN_CARD rows at the given positions as invoice expenses (creating the unknown cards), in one transaction. A row k/N becomes the whole purchase with N installments, so the next invoices match it. Each row may carry `tags`: left out, the tag rules tag the new expense; given (even `[]`), the expense gets exactly those tags as manual ones. Bad tags fail the whole confirmation. An import can be confirmed once.
	//	@Tags			imports
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string								true	"Execution ID"
	//	@Param			body	body		dto.ConfirmInvoiceImportRequestDTO	true	"Rows to add"
	//	@Success		200		{object}	shared.Response{data=dto.InvoiceImportDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		409		{object}	shared.ErrorResponse	"Not CONCLUDED, or already confirmed"
	//	@Failure		422		{object}	shared.ErrorResponse	"A position isn't an addable row, the tags are invalid, or no row was chosen"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/imports/{id}/confirm [post]
	Confirm(c *gin.Context)
}
