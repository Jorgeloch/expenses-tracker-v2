package shared

import (
	"context"

	"github.com/gin-gonic/gin"
)

// ActiveUserChecker tells whether the authenticated user's account still exists: nil when
// it does, domainerr.ErrUnauthorized when it doesn't (implemented by user.CheckActiveUser).
type ActiveUserChecker interface {
	Execute(ctx context.Context) error
}

// RequireActiveUser rejects requests whose account was deleted, even with a valid token
// (ADR 0025). It must run after RequireAuth, which puts the user in the context.
func RequireActiveUser(checker ActiveUserChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := checker.Execute(c.Request.Context()); err != nil {
			RespondError(c, err)
			return
		}
		c.Next()
	}
}
