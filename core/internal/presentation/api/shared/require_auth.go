package shared

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// TokenVerifier checks an access token and returns the user it belongs to.
type TokenVerifier interface {
	Verify(token string) (valueobject.ID, error)
}

// RequireAuth rejects requests without a valid `Authorization: Bearer <token>` header.
// On success it stores the user ID in the request context (actor.WithUser), where use
// cases and the audit callbacks read it.
func RequireAuth(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, found := strings.Cut(c.GetHeader("Authorization"), " ")
		if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
			RespondError(c, fmt.Errorf("%w: missing bearer token", domainerr.ErrUnauthorized))
			return
		}

		userID, err := verifier.Verify(token)
		if err != nil {
			RespondError(c, err)
			return
		}

		c.Request = c.Request.WithContext(actor.WithUser(c.Request.Context(), userID))
		c.Next()
	}
}
