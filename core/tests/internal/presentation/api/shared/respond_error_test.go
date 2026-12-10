package shared_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
)

func TestRespondError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		err    error
		status int
		body   string
	}{
		{domainerr.Validation("bad"), http.StatusUnprocessableEntity, `{"error":{"code":"validation_error","message":"validation error: bad"}}`},
		{fmt.Errorf("%w: user", domainerr.ErrNotFound), http.StatusNotFound, `{"error":{"code":"not_found","message":"not found: user"}}`},
		{domainerr.ErrConflict, http.StatusConflict, `{"error":{"code":"conflict","message":"conflict"}}`},
		{domainerr.ErrUnauthorized, http.StatusUnauthorized, `{"error":{"code":"unauthorized","message":"unauthorized"}}`},
		{fmt.Errorf("%w: queue full", domainerr.ErrUnavailable), http.StatusServiceUnavailable, `{"error":{"code":"unavailable","message":"unavailable: queue full"}}`},
		{errors.New("pq: secret SQL detail"), http.StatusInternalServerError, `{"error":{"code":"internal_error","message":"internal error"}}`},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		shared.RespondError(c, tt.err)
		if rec.Code != tt.status || rec.Body.String() != tt.body {
			t.Errorf("RespondError(%v) = %d %s, want %d %s", tt.err, rec.Code, rec.Body, tt.status, tt.body)
		}
	}
}
