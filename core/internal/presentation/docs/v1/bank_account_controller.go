package v1

import "github.com/gin-gonic/gin"

// BankAccountController is the contract of the bank account endpoints.
type BankAccountController interface {
	// Create links the user to a bank.
	//
	//	@Summary		Create a bank account
	//	@Description	The closing and due days decide which bill (competence) each credit purchase goes to.
	//	@Tags			bank-accounts
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			body	body		dto.CreateBankAccountRequestDTO	true	"New account"
	//	@Success		201		{object}	shared.Response{data=dto.BankAccountDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Unknown bank or invalid days"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/bank-accounts [post]
	Create(c *gin.Context)

	// List returns the user's bank accounts.
	//
	//	@Summary	List bank accounts
	//	@Tags		bank-accounts
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param	page	query	int	false	"Page number (default 1)"	minimum(1)
	//	@Param	pageSize	query	int	false	"Items per page (default 20, at most 100)"	minimum(1)	maximum(100)
	//	@Success	200	{object}	shared.Response{data=shared.Page{items=[]dto.BankAccountDTO}}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Router		/bank-accounts [get]
	List(c *gin.Context)

	// Get returns one bank account.
	//
	//	@Summary	Get a bank account
	//	@Tags		bank-accounts
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Param		id	path		string	true	"Bank account ID"
	//	@Success	200	{object}	shared.Response{data=dto.BankAccountDTO}
	//	@Failure	401	{object}	shared.ErrorResponse
	//	@Failure	404	{object}	shared.ErrorResponse
	//	@Router		/bank-accounts/{id} [get]
	Get(c *gin.Context)

	// Update changes the nickname and bill days.
	//
	//	@Summary		Update a bank account
	//	@Description	Omitted fields are kept. Installments already generated keep their competence.
	//	@Tags			bank-accounts
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			id		path		string							true	"Bank account ID"
	//	@Param			body	body		dto.UpdateBankAccountRequestDTO	true	"Fields to change"
	//	@Success		200		{object}	shared.Response{data=dto.BankAccountDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		404		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/bank-accounts/{id} [patch]
	Update(c *gin.Context)

	// Delete soft-deletes the account and its cards.
	//
	//	@Summary		Delete a bank account
	//	@Description	Soft-deletes the account and its cards. Fails with 409 while expenses or recurring expenses are charged to it.
	//	@Tags			bank-accounts
	//	@Security		BearerAuth
	//	@Param			id	path	string	true	"Bank account ID"
	//	@Success		204
	//	@Failure		401	{object}	shared.ErrorResponse
	//	@Failure		404	{object}	shared.ErrorResponse
	//	@Failure		409	{object}	shared.ErrorResponse	"The account still has expenses"
	//	@Router			/bank-accounts/{id} [delete]
	Delete(c *gin.Context)
}
