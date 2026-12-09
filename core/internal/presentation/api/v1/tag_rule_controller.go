package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// TagRuleController implements docs.TagRuleController.
type TagRuleController struct {
	create tagrule.CreateTagRule
	list   tagrule.ListTagRules
	get    tagrule.GetTagRule
	update tagrule.UpdateTagRule
	delete tagrule.DeleteTagRule
	apply  tagrule.ApplyTagRules
}

var _ docs.TagRuleController = TagRuleController{}

// NewTagRuleController builds the controller from the v1 dependencies.
func NewTagRuleController(deps Deps) TagRuleController {
	return TagRuleController{
		create: deps.CreateTagRule, list: deps.ListTagRules, get: deps.GetTagRule,
		update: deps.UpdateTagRule, delete: deps.DeleteTagRule, apply: deps.ApplyTagRules,
	}
}

// Create handles POST /tag-rules.
func (ctl TagRuleController) Create(c *gin.Context) {
	var req dto.CreateTagRuleRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	out, err := ctl.create.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusCreated, out, err)
}

// List handles GET /tag-rules.
func (ctl TagRuleController) List(c *gin.Context) {
	var req dto.ListTagRulesRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Get handles GET /tag-rules/:id.
func (ctl TagRuleController) Get(c *gin.Context) {
	out, err := ctl.get.Execute(c.Request.Context(), c.Param("id"))
	shared.Respond(c, http.StatusOK, out, err)
}

// Update handles PATCH /tag-rules/:id.
func (ctl TagRuleController) Update(c *gin.Context) {
	var req dto.UpdateTagRuleRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.update.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Delete handles DELETE /tag-rules/:id.
func (ctl TagRuleController) Delete(c *gin.Context) {
	shared.RespondNoContent(c, ctl.delete.Execute(c.Request.Context(), c.Param("id")))
}

// Apply handles POST /tag-rules/apply.
func (ctl TagRuleController) Apply(c *gin.Context) {
	var req dto.ApplyTagRulesRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	out, err := ctl.apply.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}
