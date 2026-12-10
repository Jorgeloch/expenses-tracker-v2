package v1

import (
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// ExpenseController implements docs.ExpenseController.
type ExpenseController struct {
	setTags expense.SetExpenseTags
	create  expense.CreateExpense
	list    expense.ListExpenses
	get     expense.GetExpense
	delete  expense.DeleteExpense
}

var _ docs.ExpenseController = ExpenseController{}

// NewExpenseController builds the controller from the v1 dependencies.
func NewExpenseController(deps Deps) ExpenseController {
	return ExpenseController{setTags: deps.SetExpenseTags, create: deps.CreateExpense, list: deps.ListExpenses, get: deps.GetExpense, delete: deps.DeleteExpense}
}

// Create handles POST /expenses.
func (ctl ExpenseController) Create(c *gin.Context) {
	var req dto.CreateExpenseRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	out, err := ctl.create.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusCreated, out, err)
}

// List handles GET /expenses.
func (ctl ExpenseController) List(c *gin.Context) {
	var req dto.ListExpensesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Get handles GET /expenses/:id.
func (ctl ExpenseController) Get(c *gin.Context) {
	out, err := ctl.get.Execute(c.Request.Context(), c.Param("id"))
	shared.Respond(c, http.StatusOK, out, err)
}

// Delete handles DELETE /expenses/:id.
func (ctl ExpenseController) Delete(c *gin.Context) {
	shared.RespondNoContent(c, ctl.delete.Execute(c.Request.Context(), c.Param("id")))
}

// SetTags handles PUT /expenses/:id/tags.
func (ctl ExpenseController) SetTags(c *gin.Context) {
	var req appdto.SetItemTagsRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.setTags.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}
