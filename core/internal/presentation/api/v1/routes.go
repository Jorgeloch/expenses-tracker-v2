// Package v1 implements version 1 of the REST API. Each controller implements its
// interface from internal/presentation/docs/v1, where the routes are documented.
//
// Controllers only translate HTTP to use-case calls and back; business rules stay in the
// domain and application layers.
package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
)

// BasePath is the prefix of every v1 route; it matches @BasePath in docs/v1.
const BasePath = "/api/v1"

// Deps are the use cases and services the v1 routes need.
type Deps struct {
	RegisterUser user.RegisterUser
	LoginUser    user.LoginUser
	GetMe        user.GetMe
	UpdateMe     user.UpdateMe
	DeleteMe     user.DeleteMe

	Tokens shared.TokenVerifier
}

// Mount registers every v1 route under BasePath:
//
//	POST   /auth/register
//	POST   /auth/login
//	GET    /me            (auth)
//	PATCH  /me            (auth)
//	DELETE /me            (auth)
func Mount(r gin.IRouter, deps Deps) {
	users := NewUserController(deps)

	v1 := r.Group(BasePath)
	v1.POST("/auth/register", users.Register)
	v1.POST("/auth/login", users.Login)

	authed := v1.Group("", shared.RequireAuth(deps.Tokens))
	authed.GET("/me", users.GetMe)
	authed.PATCH("/me", users.UpdateMe)
	authed.DELETE("/me", users.DeleteMe)
}
