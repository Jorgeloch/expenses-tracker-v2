package v1

import "github.com/gin-gonic/gin"

// CardController is the contract of the card endpoints.
type CardController interface {
	// Create adds a card to a bank account.
	//
	//	@Summary	Create a card
	//	@Tags		cards
	//	@Accept		json
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id		path		string						true	"Bank account ID"
	//	@Param		body	body		dto.CreateCardRequestDTO	true	"New card"
	//	@Success	201		{object}	shared.Response{data=dto.CardDTO}
	//	@Failure	400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401		{object}	shared.ErrorResponse
	//	@Failure	404		{object}	shared.ErrorResponse	"Unknown bank account"
	//	@Failure	409		{object}	shared.ErrorResponse	"The account already has a card with these last digits"
	//	@Failure	422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/bank-accounts/{id}/cards [post]
	Create(c *gin.Context)

	// List returns the cards of a bank account.
	//
	//	@Summary	List the cards of a bank account
	//	@Tags		cards
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Bank account ID"
	//	@Param	page	query	int	false	"Page number (default 1)"	minimum(1)
	//	@Param	pageSize	query	int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200	{object}	shared.Response{data=shared.Page{items=[]dto.CardDTO}}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/bank-accounts/{id}/cards [get]
	List(c *gin.Context)

	// Update changes a card's last digits or nickname.
	//
	//	@Summary	Update a card
	//	@Tags		cards
	//	@Accept		json
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id		path		string					true	"Card ID"
	//	@Param		body	body		dto.UpdateCardRequestDTO	true	"Fields to change"
	//	@Success	200		{object}	shared.Response{data=dto.CardDTO}
	//	@Failure	400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure	401		{object}	shared.ErrorResponse
	//	@Failure	404		{object}	shared.ErrorResponse
	//	@Failure	409		{object}	shared.ErrorResponse	"The account already has a card with these last digits"
	//	@Failure	422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router		/cards/{id} [patch]
	Update(c *gin.Context)

	// Delete soft-deletes a card. Expenses charged to it keep pointing to it.
	//
	//	@Summary	Delete a card
	//	@Tags		cards
	//	@Security	BearerAuth
	//	@Param		id	path	string	true	"Card ID"
	//	@Success	204
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/cards/{id} [delete]
	Delete(c *gin.Context)
}
