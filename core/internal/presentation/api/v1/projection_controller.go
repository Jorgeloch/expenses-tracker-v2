package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// ProjectionController implements docs.ProjectionController.
type ProjectionController struct {
	get   projection.GetProjection
	month projection.GetProjectionMonth
}

var _ docs.ProjectionController = ProjectionController{}

// NewProjectionController builds the controller from the v1 dependencies.
func NewProjectionController(deps Deps) ProjectionController {
	return ProjectionController{get: deps.GetProjection, month: deps.GetProjectionMonth}
}

// Get handles GET /projection.
func (ctl ProjectionController) Get(c *gin.Context) {
	var req dto.GetProjectionRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.get.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Month handles GET /projection/:month.
func (ctl ProjectionController) Month(c *gin.Context) {
	out, err := ctl.month.Execute(c.Request.Context(), c.Param("month"))
	shared.Respond(c, http.StatusOK, out, err)
}
