package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// BankController implements docs.BankController.
type BankController struct {
	listBanks bank.ListBanks
}

var _ docs.BankController = BankController{}

// NewBankController builds the controller from the v1 dependencies.
func NewBankController(deps Deps) BankController {
	return BankController{listBanks: deps.ListBanks}
}

// List handles GET /banks.
func (ctl BankController) List(c *gin.Context) {
	out, err := ctl.listBanks.Execute(c.Request.Context())
	shared.Respond(c, http.StatusOK, out, err)
}
