package shared_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type checkerFunc func(context.Context) error

func (f checkerFunc) Execute(ctx context.Context) error { return f(ctx) }

func TestRequireActiveUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantNext   bool
		wantCode   string
	}{
		{"active", nil, http.StatusOK, true, ""},
		{"deleted account", fmt.Errorf("%w: gone", domainerr.ErrUnauthorized), http.StatusUnauthorized, false, "unauthorized"},
		{"lookup failure", errors.New("database down"), http.StatusInternalServerError, false, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			r := gin.New()
			r.GET("/x", shared.RequireActiveUser(checkerFunc(func(context.Context) error { return tt.err })),
				func(c *gin.Context) {
					called = true
					shared.Respond(c, http.StatusOK, map[string]string{"ok": "yes"}, nil)
				})

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))

			if rec.Code != tt.wantStatus || called != tt.wantNext {
				t.Fatalf("got %d (next called: %v), want %d (%v): %s", rec.Code, called, tt.wantStatus, tt.wantNext, rec.Body)
			}
			if tt.wantCode != "" {
				status, env := ts.CallEnvelope(t, r, http.MethodGet, "/x", "", "")
				if status != tt.wantStatus || env == nil || !strings.Contains(string(env.Data), tt.wantCode) {
					t.Errorf("envelope = %d %+v, want error code %q", status, env, tt.wantCode)
				}
			}
		})
	}
}
