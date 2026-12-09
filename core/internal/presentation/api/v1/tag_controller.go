package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// TagController implements docs.TagController.
type TagController struct {
	create tag.CreateTag
	list   tag.ListTags
	get    tag.GetTag
	update tag.UpdateTag
	delete tag.DeleteTag
}

var _ docs.TagController = TagController{}

// NewTagController builds the controller from the v1 dependencies.
func NewTagController(deps Deps) TagController {
	return TagController{create: deps.CreateTag, list: deps.ListTags, get: deps.GetTag, update: deps.UpdateTag, delete: deps.DeleteTag}
}

// Create handles POST /tags.
func (ctl TagController) Create(c *gin.Context) {
	var req dto.CreateTagRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	out, err := ctl.create.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusCreated, out, err)
}

// List handles GET /tags.
func (ctl TagController) List(c *gin.Context) {
	var req dto.ListTagsRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Get handles GET /tags/:id.
func (ctl TagController) Get(c *gin.Context) {
	out, err := ctl.get.Execute(c.Request.Context(), c.Param("id"))
	shared.Respond(c, http.StatusOK, out, err)
}

// Update handles PATCH /tags/:id.
func (ctl TagController) Update(c *gin.Context) {
	var req dto.UpdateTagRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.update.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Delete handles DELETE /tags/:id.
func (ctl TagController) Delete(c *gin.Context) {
	shared.RespondNoContent(c, ctl.delete.Execute(c.Request.Context(), c.Param("id")))
}
