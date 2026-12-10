package shared

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireJSON refuses requests that carry a body that isn't application/json (parameters such
// as charset are fine) with 415 unsupported_media_type. A text/plain POST is a "simple"
// cross-site request that needs no CORS preflight; refusing it keeps cross-site pages from
// reaching the JSON routes (ADR 0032). Requests without a body pass.
func RequireJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		if hasBody(c.Request) {
			mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
			if err != nil || mediaType != "application/json" {
				WriteError(c, http.StatusUnsupportedMediaType, "unsupported_media_type", "the request body must be application/json")
				return
			}
		}
		c.Next()
	}
}

// hasBody reports whether the request has a body: a length above zero, or an unknown length
// (chunked).
func hasBody(r *http.Request) bool {
	return r.ContentLength > 0 || r.ContentLength < 0
}
