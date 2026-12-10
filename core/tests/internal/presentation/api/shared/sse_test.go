package shared_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
)

func TestSSE(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	shared.StartSSE(c)
	shared.WriteSSE(c, "status", map[string]string{"status": "QUEUED"})
	shared.WriteSSEComment(c, "keep-alive")

	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" || rec.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("headers = %v", rec.Header())
	}
	want := "event: status\ndata: {\"status\":\"QUEUED\"}\n\n: keep-alive\n\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body.String(), want)
	}
}
