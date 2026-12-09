package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// BankAccountController implements docs.BankAccountController.
type BankAccountController struct {
	create bankaccount.CreateBankAccount
	list   bankaccount.ListBankAccounts
	get    bankaccount.GetBankAccount
	update bankaccount.UpdateBankAccount
	delete bankaccount.DeleteBankAccount
}

var _ docs.BankAccountController = BankAccountController{}

// NewBankAccountController builds the controller from the v1 dependencies.
func NewBankAccountController(deps Deps) BankAccountController {
	return BankAccountController{
		create: deps.CreateBankAccount,
		list:   deps.ListBankAccounts,
		get:    deps.GetBankAccount,
		update: deps.UpdateBankAccount,
		delete: deps.DeleteBankAccount,
	}
}

// Create handles POST /bank-accounts.
func (ctl BankAccountController) Create(c *gin.Context) {
	var req dto.CreateBankAccountRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	out, err := ctl.create.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusCreated, out, err)
}

// List handles GET /bank-accounts.
func (ctl BankAccountController) List(c *gin.Context) {
	var req dto.ListBankAccountsRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Get handles GET /bank-accounts/:id.
func (ctl BankAccountController) Get(c *gin.Context) {
	out, err := ctl.get.Execute(c.Request.Context(), c.Param("id"))
	shared.Respond(c, http.StatusOK, out, err)
}

// Update handles PATCH /bank-accounts/:id.
func (ctl BankAccountController) Update(c *gin.Context) {
	var req dto.UpdateBankAccountRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.update.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Delete handles DELETE /bank-accounts/:id.
func (ctl BankAccountController) Delete(c *gin.Context) {
	shared.RespondNoContent(c, ctl.delete.Execute(c.Request.Context(), c.Param("id")))
}
