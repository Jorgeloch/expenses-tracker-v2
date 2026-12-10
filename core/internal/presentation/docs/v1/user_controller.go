package v1

import "github.com/gin-gonic/gin"

// UserController is the contract of the account endpoints: registration, login and the
// authenticated user's own account (/me).
type UserController interface {
	// Register creates an account and returns a session.
	//
	//	@Summary		Register
	//	@Description	Creates an account and returns an access token.
	//	@Tags			auth
	//	@Accept			json
	//	@Produce		json
	//	@Param			body	body		dto.RegisterUserRequestDTO	true	"New account"
	//	@Success		201		{object}	shared.Response{data=dto.RegisterUserResponseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		409		{object}	shared.ErrorResponse	"Email already registered"
	//	@Failure		422		{object}	shared.ErrorResponse	"Invalid name, email or password"
	//	@Router			/auth/register [post]
	Register(c *gin.Context)

	// Login checks the credentials and returns a session.
	//
	//	@Summary		Log in
	//	@Description	Returns an access token. A wrong password and an unknown email give the same 401.
	//	@Tags			auth
	//	@Accept			json
	//	@Produce		json
	//	@Param			body	body		dto.LoginUserRequestDTO	true	"Credentials"
	//	@Success		200		{object}	shared.Response{data=dto.LoginUserResponseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse	"Invalid email or password"
	//	@Router			/auth/login [post]
	Login(c *gin.Context)

	// GetMe returns the authenticated user.
	//
	//	@Summary	Get my account
	//	@Tags		me
	//	@Produce	json
	//	@Security	BearerAuth
	//	@Success	200	{object}	shared.Response{data=dto.UserDTO}
	//	@Failure	401	{object}	shared.ErrorResponse	"Missing or invalid token, or the account was deleted"
	//	@Router		/me [get]
	GetMe(c *gin.Context)

	// UpdateMe changes the authenticated user's profile.
	//
	//	@Summary		Update my account
	//	@Description	Changes the name. Omitted fields are kept.
	//	@Tags			me
	//	@Accept			json
	//	@Produce		json
	//	@Security		BearerAuth
	//	@Param			body	body		dto.UpdateMeRequestDTO	true	"Fields to change"
	//	@Success		200		{object}	shared.Response{data=dto.UserDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse
	//	@Failure		422		{object}	shared.ErrorResponse	"Invalid value"
	//	@Router			/me [patch]
	UpdateMe(c *gin.Context)

	// DeleteMe closes the account (LGPD right to erasure).
	//
	//	@Summary		Delete my account
	//	@Description	LGPD right to erasure: erases the account. The name, email and password are anonymized, every record (bank accounts, cards, expenses, incomes, recurring expenses, tags, rules, imports) is soft-deleted with its text scrubbed, and the token stops working on every route. Nothing can be recovered. The email can be registered again.
	//	@Tags			me
	//	@Security		BearerAuth
	//	@Success		204
	//	@Failure		401	{object}	shared.ErrorResponse
	//	@Router			/me [delete]
	DeleteMe(c *gin.Context)
}
