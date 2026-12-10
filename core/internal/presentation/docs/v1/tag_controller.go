package v1

import "github.com/gin-gonic/gin"

// TagController is the contract of the tag endpoints. Tags are per user and their names are
// unique ignoring case; person tags can carry a share of an expense's amount.
type TagController interface {
	// Create adds a tag.
	//
	//	@Summary	Create a tag
	//	@Tags		tags
	//	@Accept		json
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		body	body		dto.CreateTagRequestDTO	true	"New tag"
	//	@Success	201		{object}	shared.Response{data=dto.TagDTO}
	//	@Failure	400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401		{object}	shared.ErrorResponse
	//	@Failure	409		{object}	shared.ErrorResponse	"The name is already taken"
	//	@Failure	422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/tags [post]
	Create(c *gin.Context)

	// List returns the user's tags.
	//
	//	@Summary	List tags
	//	@Tags		tags
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		person		query		string	false	"Only person tags (true) or only normal ones (false)"	Enums(true, false)
	//	@Param		page		query		int		false	"Page number (default 1)"	minimum(1)
	//	@Param		pageSize	query		int		false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200			{object}	shared.Response{data=shared.Page{items=[]dto.TagDTO}}
	//	@Failure	401			{object}	shared.ErrorResponse
	//	@Failure	422			{object}	shared.ErrorResponse
	//	@Router		/tags [get]
	List(c *gin.Context)

	// Get returns one tag.
	//
	//	@Summary	Get a tag
	//	@Tags		tags
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Tag ID"
	//	@Success	200	{object}	shared.Response{data=dto.TagDTO}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/tags/{id} [get]
	Get(c *gin.Context)

	// Update changes a tag.
	//
	//	@Summary		Update a tag
	//	@Description	Omitted fields are kept. A person tag can't become a normal one while shares use it.
	//	@Tags			tags
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string					true	"Tag ID"
	//	@Param			body	body		dto.UpdateTagRequestDTO	true	"Fields to change"
	//	@Success		200		{object}	shared.Response{data=dto.TagDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		409		{object}	shared.ErrorResponse	"The name is taken, or shares still use the tag"
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/tags/{id} [patch]
	Update(c *gin.Context)

	// Delete removes a tag from every item and rule.
	//
	//	@Summary	Delete a tag
	//	@Tags		tags
	//	@Security	BearerAuth
	//	@Param		id	path	string	true	"Tag ID"
	//	@Success	204
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/tags/{id} [delete]
	Delete(c *gin.Context)
}
