package v1

import (
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// RecurringExpenseController implements docs.RecurringExpenseController.
type RecurringExpenseController struct {
	setTags         recurringexpense.SetRecurringExpenseTags
	create          recurringexpense.CreateRecurringExpense
	list            recurringexpense.ListRecurringExpenses
	get             recurringexpense.GetRecurringExpense
	series          recurringexpense.GetRecurringExpenseSeries
	update          recurringexpense.UpdateRecurringExpense
	stop            recurringexpense.StopRecurringExpense
	delete          recurringexpense.DeleteRecurringExpense
	setOccurrence   recurringexpense.SetRecurringExpenseOccurrence
	clearOccurrence recurringexpense.ClearRecurringExpenseOccurrence
}

var _ docs.RecurringExpenseController = RecurringExpenseController{}

// NewRecurringExpenseController builds the controller from the v1 dependencies.
func NewRecurringExpenseController(deps Deps) RecurringExpenseController {
	return RecurringExpenseController{setTags: deps.SetRecurringExpenseTags,
		create:          deps.CreateRecurringExpense,
		list:            deps.ListRecurringExpenses,
		get:             deps.GetRecurringExpense,
		series:          deps.GetRecurringExpenseSeries,
		update:          deps.UpdateRecurringExpense,
		stop:            deps.StopRecurringExpense,
		delete:          deps.DeleteRecurringExpense,
		setOccurrence:   deps.SetRecurringExpenseOccurrence,
		clearOccurrence: deps.ClearRecurringExpenseOccurrence,
	}
}

// Create handles POST /recurring-expenses.
func (ctl RecurringExpenseController) Create(c *gin.Context) {
	var req dto.CreateRecurringExpenseRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	out, err := ctl.create.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusCreated, out, err)
}

// List handles GET /recurring-expenses?from=&to=.
func (ctl RecurringExpenseController) List(c *gin.Context) {
	var req dto.ListRecurringExpensesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Get handles GET /recurring-expenses/:id.
func (ctl RecurringExpenseController) Get(c *gin.Context) {
	out, err := ctl.get.Execute(c.Request.Context(), c.Param("id"))
	shared.Respond(c, http.StatusOK, out, err)
}

// Series handles GET /recurring-expenses/:id/series.
func (ctl RecurringExpenseController) Series(c *gin.Context) {
	var req dto.GetRecurringExpenseSeriesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.series.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Update handles PATCH /recurring-expenses/:id?from=.
func (ctl RecurringExpenseController) Update(c *gin.Context) {
	var req dto.UpdateRecurringExpenseRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID, req.From = c.Param("id"), c.Query("from")
	out, err := ctl.update.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Stop handles POST /recurring-expenses/:id/stop.
func (ctl RecurringExpenseController) Stop(c *gin.Context) {
	var req dto.StopRecurringExpenseRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.stop.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Delete handles DELETE /recurring-expenses/:id.
func (ctl RecurringExpenseController) Delete(c *gin.Context) {
	shared.RespondNoContent(c, ctl.delete.Execute(c.Request.Context(), c.Param("id")))
}

// SetOccurrence handles PUT /recurring-expenses/:id/occurrences/:date.
func (ctl RecurringExpenseController) SetOccurrence(c *gin.Context) {
	var req dto.SetRecurringExpenseOccurrenceRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID, req.Date = c.Param("id"), c.Param("date")
	shared.RespondNoContent(c, ctl.setOccurrence.Execute(c.Request.Context(), req))
}

// ClearOccurrence handles DELETE /recurring-expenses/:id/occurrences/:date.
func (ctl RecurringExpenseController) ClearOccurrence(c *gin.Context) {
	shared.RespondNoContent(c, ctl.clearOccurrence.Execute(c.Request.Context(), c.Param("id"), c.Param("date")))
}

// SetTags handles PUT /recurring-expenses/:id/tags.
func (ctl RecurringExpenseController) SetTags(c *gin.Context) {
	var req appdto.SetItemTagsRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.setTags.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}
