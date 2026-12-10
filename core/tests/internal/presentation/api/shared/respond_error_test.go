package shared_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestRespondError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		err     error
		status  int
		code    string
		message string
	}{
		{domainerr.Validation("bad"), http.StatusUnprocessableEntity, "validation_error", "validation error: bad"},
		{fmt.Errorf("%w: user", domainerr.ErrNotFound), http.StatusNotFound, "not_found", "not found: user"},
		{domainerr.ErrConflict, http.StatusConflict, "conflict", "conflict"},
		{domainerr.ErrUnauthorized, http.StatusUnauthorized, "unauthorized", "unauthorized"},
		{fmt.Errorf("%w: queue full", domainerr.ErrUnavailable), http.StatusServiceUnavailable, "unavailable", "unavailable: queue full"},
		{errors.New("pq: secret SQL detail"), http.StatusInternalServerError, "internal_error", "internal error"},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		shared.RespondError(c, tt.err)

		var got ts.Envelope
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("invalid JSON %s", rec.Body)
		}
		ts.CheckEnvelope(t, rec.Code, got, rec.Body.Bytes())
		if rec.Code != tt.status || got.Message != tt.message || string(got.Data) != `{"code":"`+tt.code+`"}` {
			t.Errorf("RespondError(%v) = %d %s, want %d %s %q", tt.err, rec.Code, rec.Body, tt.status, tt.code, tt.message)
		}
	}
}

func TestRespondErrorTooManyRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := map[string]struct {
		wait time.Duration
		want string
	}{
		"whole seconds":    {90 * time.Second, "90"},
		"rounded up":       {90*time.Second + 200*time.Millisecond, "91"},
		"under a second":   {400 * time.Millisecond, "1"},
		"zero is one":      {0, "1"},
		"a whole window":   {15 * time.Minute, "900"},
		"just over a unit": {time.Second + time.Nanosecond, "2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			shared.RespondError(c, fmt.Errorf("login: %w", domainerr.TooManyRequests(tt.wait)))

			var got ts.Envelope
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON %s", rec.Body)
			}
			ts.CheckEnvelope(t, rec.Code, got, rec.Body.Bytes())
			if rec.Code != http.StatusTooManyRequests || string(got.Data) != `{"code":"too_many_requests"}` {
				t.Errorf("got %d %s, want 429 too_many_requests", rec.Code, rec.Body)
			}
			if h := rec.Header().Get("Retry-After"); h != tt.want {
				t.Errorf("Retry-After = %q, want %q", h, tt.want)
			}
		})
	}
}
