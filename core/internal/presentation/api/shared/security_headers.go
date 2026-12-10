package shared

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders sets the response headers that harden the API (ADR 0032).
//
// Every response gets X-Content-Type-Options and Referrer-Policy. Responses under apiPrefix
// (the JSON API) also get Cache-Control: no-store (financial data must not be cached),
// X-Frame-Options and a CSP that allows nothing, since they are never rendered. The Swagger UI
// is left out of those, because it needs its own scripts and styles.
func SecurityHeaders(apiPrefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(c.Request.URL.Path, apiPrefix) {
			h.Set("Cache-Control", "no-store")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		}
		c.Next()
	}
}
