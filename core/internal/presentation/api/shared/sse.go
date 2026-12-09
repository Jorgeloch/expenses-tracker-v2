package shared

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// StartSSE starts a Server-Sent Events response: status 200, the event-stream headers,
// and no write deadline (the server's WriteTimeout would cut long streams).
func StartSSE(c *gin.Context) {
	h := c.Writer.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no") // tell proxies such as nginx not to buffer the stream
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Time{})
	c.Status(http.StatusOK)
	c.Writer.WriteHeaderNow()
	c.Writer.Flush()
}

// WriteSSE sends one event whose data is v as JSON. It returns false when the client is
// gone, so the handler can stop.
func WriteSSE(c *gin.Context, event string, v any) bool {
	data, err := json.Marshal(v)
	if err != nil {
		return false
	}
	if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return false
	}
	c.Writer.Flush()
	return true
}

// WriteSSEComment sends a comment line, which clients ignore; it keeps idle connections
// (and proxies) from timing out.
func WriteSSEComment(c *gin.Context, text string) bool {
	if _, err := fmt.Fprintf(c.Writer, ": %s\n\n", text); err != nil {
		return false
	}
	c.Writer.Flush()
	return true
}
