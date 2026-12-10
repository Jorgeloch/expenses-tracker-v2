package shared

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxJSONBodyBytes is the largest request body of the JSON routes: 1 MiB.
const MaxJSONBodyBytes = 1 << 20

// LimitBody refuses request bodies over max bytes with 413 payload_too_large. A declared
// Content-Length over the limit is refused at once; a body of unknown length is cut off
// while it is read, and the decoding error becomes a 413 in RespondBadRequest.
func LimitBody(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > max {
			WriteError(c, http.StatusRequestEntityTooLarge, "payload_too_large", "request body is too large")
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		}
		c.Next()
	}
}
