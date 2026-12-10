package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// ReceivableController implements docs.ReceivableController.
type ReceivableController struct {
	list  receivable.ListReceivables
	lines receivable.ListReceivableLines
}

var _ docs.ReceivableController = ReceivableController{}

// NewReceivableController builds the controller from the v1 dependencies.
func NewReceivableController(deps Deps) ReceivableController {
	return ReceivableController{list: deps.ListReceivables, lines: deps.ListReceivableLines}
}

// List handles GET /receivables.
func (ctl ReceivableController) List(c *gin.Context) {
	var req dto.ListReceivablesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Lines handles GET /receivables/:tagId.
func (ctl ReceivableController) Lines(c *gin.Context) {
	var req dto.ListReceivableLinesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	req.TagID = c.Param("tagId")
	out, err := ctl.lines.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}
