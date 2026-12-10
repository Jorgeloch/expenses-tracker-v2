package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/report"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/report/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// ReportController implements docs.ReportController.
type ReportController struct {
	tags report.GetTagReport
}

var _ docs.ReportController = ReportController{}

// NewReportController builds the controller from the v1 dependencies.
func NewReportController(deps Deps) ReportController {
	return ReportController{tags: deps.GetTagReport}
}

// Tags handles GET /reports/tags.
func (ctl ReportController) Tags(c *gin.Context) {
	var req dto.GetTagReportRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.tags.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}
