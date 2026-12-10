package v1

import "github.com/gin-gonic/gin"

// TagRuleController is the contract of the tag rule endpoints. A rule tags items that match
// its conditions; rules run when an item is created, in the invoice import and on apply,
// never when an item is edited.
type TagRuleController interface {
	// Create adds a rule.
	//
	//	@Summary		Create a tag rule
	//	@Description	When two rules give the same tag, the one with the lower `priority` number wins; ties go to the older rule.
	//	@Tags		tag-rules
	//	@Accept		json
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		body	body		dto.CreateTagRuleRequestDTO	true	"New rule"
	//	@Success	201		{object}	shared.Response{data=dto.TagRuleDTO}
	//	@Failure	400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401		{object}	shared.ErrorResponse
	//	@Failure	422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/tag-rules [post]
	Create(c *gin.Context)

	// List returns the user's rules.
	//
	//	@Summary	List tag rules
	//	@Tags		tag-rules
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		page		query		int	false	"Page number (default 1)"	minimum(1)
	//	@Param		pageSize	query		int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200			{object}	shared.Response{data=shared.Page{items=[]dto.TagRuleDTO}}
	//	@Failure	401			{object}	shared.ErrorResponse
	//	@Failure	422			{object}	shared.ErrorResponse
	//	@Router		/tag-rules [get]
	List(c *gin.Context)

	// Get returns one rule.
	//
	//	@Summary	Get a tag rule
	//	@Tags		tag-rules
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Rule ID"
	//	@Success	200	{object}	shared.Response{data=dto.TagRuleDTO}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/tag-rules/{id} [get]
	Get(c *gin.Context)

	// Update changes a rule.
	//
	//	@Summary	Update a tag rule
	//	@Tags		tag-rules
	//	@Accept		json
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id		path		string						true	"Rule ID"
	//	@Param		body	body		dto.UpdateTagRuleRequestDTO	true	"Fields to change"
	//	@Success	200		{object}	shared.Response{data=dto.TagRuleDTO}
	//	@Failure	400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401		{object}	shared.ErrorResponse
	//	@Failure	404		{object}	shared.ErrorResponse
	//	@Failure	422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/tag-rules/{id} [patch]
	Update(c *gin.Context)

	// Delete removes a rule.
	//
	//	@Summary		Delete a tag rule
	//	@Description	The tags the rule gave stay on their items as manual tags.
	//	@Tags			tag-rules
	//	@Security		BearerAuth
	//	@Param			id	path	string	true	"Rule ID"
	//	@Success		204
	//	@Failure		401	{object}	shared.ErrorResponse
	//	@Failure		404	{object}	shared.ErrorResponse
	//	@Router			/tag-rules/{id} [delete]
	Delete(c *gin.Context)

	// Apply runs the enabled rules over existing items.
	//
	//	@Summary		Apply the tag rules
	//	@Description	Runs the rules over the expenses dated in the range and the series active in it (the whole history when no bound is given), in one transaction. Manual tags and dismissed tags are left alone.
	//	@Tags			tag-rules
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			body	body		dto.ApplyTagRulesRequestDTO	true	"Optional date range"
	//	@Success		200		{object}	shared.Response{data=dto.ApplyTagRulesResponseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/tag-rules/apply [post]
	Apply(c *gin.Context)
}
