package shared_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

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
