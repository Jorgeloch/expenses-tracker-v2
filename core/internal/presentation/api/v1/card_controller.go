package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// CardController implements docs.CardController.
type CardController struct {
	create card.CreateCard
	list   card.ListCards
	update card.UpdateCard
	delete card.DeleteCard
}

var _ docs.CardController = CardController{}

// NewCardController builds the controller from the v1 dependencies.
func NewCardController(deps Deps) CardController {
	return CardController{create: deps.CreateCard, list: deps.ListCards, update: deps.UpdateCard, delete: deps.DeleteCard}
}

// Create handles POST /bank-accounts/:id/cards.
func (ctl CardController) Create(c *gin.Context) {
	var req dto.CreateCardRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.BankAccountID = c.Param("id")
	out, err := ctl.create.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusCreated, out, err)
}

// List handles GET /bank-accounts/:id/cards.
func (ctl CardController) List(c *gin.Context) {
	var req dto.ListCardsRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	req.BankAccountID = c.Param("id")
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Update handles PATCH /cards/:id.
func (ctl CardController) Update(c *gin.Context) {
	var req dto.UpdateCardRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.update.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Delete handles DELETE /cards/:id.
func (ctl CardController) Delete(c *gin.Context) {
	shared.RespondNoContent(c, ctl.delete.Execute(c.Request.Context(), c.Param("id")))
}
