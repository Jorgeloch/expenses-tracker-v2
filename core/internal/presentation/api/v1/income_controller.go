package v1

import (
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// IncomeController implements docs.IncomeController.
type IncomeController struct {
	setTags         income.SetIncomeTags
	create          income.CreateIncome
	list            income.ListIncomes
	get             income.GetIncome
	series          income.GetIncomeSeries
	update          income.UpdateIncome
	stop            income.StopIncome
	delete          income.DeleteIncome
	setOccurrence   income.SetIncomeOccurrence
	clearOccurrence income.ClearIncomeOccurrence
}

var _ docs.IncomeController = IncomeController{}

// NewIncomeController builds the controller from the v1 dependencies.
func NewIncomeController(deps Deps) IncomeController {
	return IncomeController{setTags: deps.SetIncomeTags,
		create:          deps.CreateIncome,
		list:            deps.ListIncomes,
		get:             deps.GetIncome,
		series:          deps.GetIncomeSeries,
		update:          deps.UpdateIncome,
		stop:            deps.StopIncome,
		delete:          deps.DeleteIncome,
		setOccurrence:   deps.SetIncomeOccurrence,
		clearOccurrence: deps.ClearIncomeOccurrence,
	}
}

// Create handles POST /incomes.
func (ctl IncomeController) Create(c *gin.Context) {
	var req dto.CreateIncomeRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	out, err := ctl.create.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusCreated, out, err)
}

// List handles GET /incomes?from=&to=.
func (ctl IncomeController) List(c *gin.Context) {
	var req dto.ListIncomesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Get handles GET /incomes/:id.
func (ctl IncomeController) Get(c *gin.Context) {
	out, err := ctl.get.Execute(c.Request.Context(), c.Param("id"))
	shared.Respond(c, http.StatusOK, out, err)
}

// Series handles GET /incomes/:id/series.
func (ctl IncomeController) Series(c *gin.Context) {
	var req dto.GetIncomeSeriesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.series.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Update handles PATCH /incomes/:id?from=.
func (ctl IncomeController) Update(c *gin.Context) {
	var req dto.UpdateIncomeRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID, req.From = c.Param("id"), c.Query("from")
	out, err := ctl.update.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Stop handles POST /incomes/:id/stop.
func (ctl IncomeController) Stop(c *gin.Context) {
	var req dto.StopIncomeRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.stop.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Delete handles DELETE /incomes/:id.
func (ctl IncomeController) Delete(c *gin.Context) {
	shared.RespondNoContent(c, ctl.delete.Execute(c.Request.Context(), c.Param("id")))
}

// SetOccurrence handles PUT /incomes/:id/occurrences/:date.
func (ctl IncomeController) SetOccurrence(c *gin.Context) {
	var req dto.SetIncomeOccurrenceRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID, req.Date = c.Param("id"), c.Param("date")
	shared.RespondNoContent(c, ctl.setOccurrence.Execute(c.Request.Context(), req))
}

// ClearOccurrence handles DELETE /incomes/:id/occurrences/:date.
func (ctl IncomeController) ClearOccurrence(c *gin.Context) {
	shared.RespondNoContent(c, ctl.clearOccurrence.Execute(c.Request.Context(), c.Param("id"), c.Param("date")))
}

// SetTags handles PUT /incomes/:id/tags.
func (ctl IncomeController) SetTags(c *gin.Context) {
	var req appdto.SetItemTagsRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.setTags.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}
