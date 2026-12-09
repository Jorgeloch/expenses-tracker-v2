package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// UserController implements docs.UserController.
type UserController struct {
	registerUser user.RegisterUser
	loginUser    user.LoginUser
	getMe        user.GetMe
	updateMe     user.UpdateMe
	deleteMe     user.DeleteMe
}

var _ docs.UserController = UserController{}

// NewUserController builds the controller from the v1 dependencies.
func NewUserController(deps Deps) UserController {
	return UserController{
		registerUser: deps.RegisterUser,
		loginUser:    deps.LoginUser,
		getMe:        deps.GetMe,
		updateMe:     deps.UpdateMe,
		deleteMe:     deps.DeleteMe,
	}
}

// Register handles POST /auth/register → 201 with a session.
func (ctl UserController) Register(c *gin.Context) {
	var req dto.RegisterUserRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBadRequest(c, err)
		return
	}
	out, err := ctl.registerUser.Execute(c.Request.Context(), req)
	if err != nil {
		shared.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// Login handles POST /auth/login → 200 with a session, or 401.
func (ctl UserController) Login(c *gin.Context) {
	var req dto.LoginUserRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBadRequest(c, err)
		return
	}
	out, err := ctl.loginUser.Execute(c.Request.Context(), req)
	if err != nil {
		shared.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// GetMe handles GET /me.
func (ctl UserController) GetMe(c *gin.Context) {
	u, err := ctl.getMe.Execute(c.Request.Context())
	if err != nil {
		shared.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

// UpdateMe handles PATCH /me.
func (ctl UserController) UpdateMe(c *gin.Context) {
	var req dto.UpdateMeRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBadRequest(c, err)
		return
	}
	u, err := ctl.updateMe.Execute(c.Request.Context(), req)
	if err != nil {
		shared.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

// DeleteMe handles DELETE /me → 204. The account is anonymized and soft-deleted (LGPD).
func (ctl UserController) DeleteMe(c *gin.Context) {
	if err := ctl.deleteMe.Execute(c.Request.Context()); err != nil {
		shared.RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
