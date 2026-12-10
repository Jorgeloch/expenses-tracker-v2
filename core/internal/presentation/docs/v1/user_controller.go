package v1

import "github.com/gin-gonic/gin"

// UserController is the contract of the account endpoints: registration, login and the
// authenticated user's own account (/me).
type UserController interface {
	// Register creates an account and returns a session.
	//
	//	@Summary		Register
	//	@Description	Creates an account and returns a session: a short-lived access token and a refresh token. Limited per client IP.
	//	@Tags			auth
	//	@Accept			json
	//	@Produce		json
	//	@Param			body	body		dto.RegisterUserRequestDTO	true	"New account"
	//	@Success		201		{object}	shared.Response{data=dto.RegisterUserResponseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		409		{object}	shared.ErrorResponse	"Email already registered"
	//	@Failure		422		{object}	shared.ErrorResponse	"Invalid name, email or password"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Failure		429		{object}	shared.ErrorResponse	"Too many registrations from this address; see the Retry-After header (whole seconds)"
	//	@Router			/auth/register [post]
	Register(c *gin.Context)

	// Login checks the credentials and returns a session.
	//
	//	@Summary		Log in
	//	@Description	Returns a session: a short-lived access token and a refresh token. A wrong password and an unknown email give the same 401. Limited per client IP and, for failed attempts, per email.
	//	@Tags			auth
	//	@Accept			json
	//	@Produce		json
	//	@Param			body	body		dto.LoginUserRequestDTO	true	"Credentials"
	//	@Success		200		{object}	shared.Response{data=dto.LoginUserResponseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON"
	//	@Failure		401		{object}	shared.ErrorResponse	"Invalid email or password"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Failure		429		{object}	shared.ErrorResponse	"Too many attempts from this address or for this email; see the Retry-After header (whole seconds)"
	//	@Router			/auth/login [post]
	Login(c *gin.Context)

	// Refresh rotates a refresh token.
	//
	//	@Summary		Refresh the session
	//	@Description	Exchanges a refresh token for a new access token and a new refresh token; the presented one can't be used again. Presenting a token that was already used or revoked ends the whole session (every token of that login) and answers 401. An unknown, expired, used, revoked token and a deleted account all give the same 401. Limited per client IP.
	//	@Tags			auth
	//	@Accept			json
	//	@Produce		json
	//	@Param			body	body		dto.RefreshSessionRequestDTO	true	"Refresh token"
	//	@Success		200		{object}	shared.Response{data=dto.RefreshSessionResponseDTO}
	//	@Failure		400		{object}	shared.ErrorResponse	"Malformed JSON or missing refreshToken"
	//	@Failure		401		{object}	shared.ErrorResponse	"Invalid, expired, used or revoked refresh token, or the account was deleted"
	//	@Failure		413		{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415		{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Failure		429		{object}	shared.ErrorResponse	"Too many requests from this address; see the Retry-After header (whole seconds)"
	//	@Router			/auth/refresh [post]
	Refresh(c *gin.Context)

	// Logout revokes a session.
	//
	//	@Summary		Log out
	//	@Description	Revokes the whole session (every refresh token of that login) the refresh token belongs to. An unknown or already revoked token also answers 204. The access token keeps working until it expires.
	//	@Tags			auth
	//	@Accept			json
	//	@Param			body	body	dto.LogoutUserRequestDTO	true	"Refresh token"
	//	@Success		204
	//	@Failure		400	{object}	shared.ErrorResponse	"Malformed JSON or missing refreshToken"
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/auth/logout [post]
	Logout(c *gin.Context)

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
	//	@Failure		413	{object}	shared.ErrorResponse	"Body over 1 MiB"
	//	@Failure		415	{object}	shared.ErrorResponse	"Body is not application/json"
	//	@Router			/me [patch]
	UpdateMe(c *gin.Context)

	// DeleteMe closes the account (LGPD right to erasure).
	//
	//	@Summary		Delete my account
	//	@Description	LGPD right to erasure: erases the account and ends every session (refresh tokens included). The name, email and password are anonymized, every record (bank accounts, cards, expenses, incomes, recurring expenses, tags, rules, imports) is soft-deleted with its text scrubbed, and the token stops working on every route. Nothing can be recovered. The email can be registered again.
	//	@Tags			me
	//	@Security		BearerAuth
	//	@Success		204
	//	@Failure		401	{object}	shared.ErrorResponse
	//	@Router			/me [delete]
	DeleteMe(c *gin.Context)
}
