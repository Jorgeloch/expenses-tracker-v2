package testsupport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/auth"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api"
	v1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"
)

// ServerOptions tweak the router built by NewServer.
type ServerOptions struct {
	Health func(context.Context) error
	Docs   bool
	// Clock fixes "today" for the use cases that need it; nil uses the real clock.
	Clock application.Clock
	// Repos lets a test inspect the fakes behind the server; nil creates new ones.
	Repos *Repositories
	// Imports are the invoice import ports; nil uses a new ImportKit.
	Imports *ImportKit
	// MaxUploadBytes caps uploads; 0 uses the default.
	MaxUploadBytes int64
}

// NewServer builds the real router on top of in-memory fakes and real JWTs.
func NewServer(t *testing.T, opts ServerOptions) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	repos := opts.Repos
	if repos == nil {
		repos = NewRepositories()
	}
	imports := opts.Imports
	if imports == nil {
		imports = NewImportKit(t)
	}
	tokens := auth.JWT{Secret: []byte("0123456789abcdef0123456789abcdef"), TTL: time.Hour}

	return api.NewRouter(api.Deps{
		V1: v1.BuildDeps(repos.V1(), v1.Services{
			Hasher: PlainHasher{}, Tokens: tokens, Clock: opts.Clock, Imports: imports.Services(opts.MaxUploadBytes),
		}),
		Health:    opts.Health,
		ServeDocs: opts.Docs,
	})
}

// Call sends a JSON request and decodes the JSON response into a map (nil for empty bodies).
func Call(t *testing.T, srv http.Handler, method, path, token, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: invalid JSON %q", method, path, rec.Body.String())
		}
	}
	return rec.Code, out
}

// ErrorCode extracts error.code from an error response.
func ErrorCode(body map[string]any) string {
	e, _ := body["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

// RegisterAndLogin creates an account through the API and returns its token.
func RegisterAndLogin(t *testing.T, srv http.Handler) string {
	t.Helper()
	if status, body := Call(t, srv, http.MethodPost, "/api/v1/auth/register", "",
		`{"name":"Jorge","email":"jorge@example.com","password":"s3cret-pass"}`); status != http.StatusCreated {
		t.Fatalf("register = %d %v", status, body)
	}
	status, body := Call(t, srv, http.MethodPost, "/api/v1/auth/login", "",
		`{"email":"jorge@example.com","password":"s3cret-pass"}`)
	if status != http.StatusOK {
		t.Fatalf("login = %d %v", status, body)
	}
	return body["token"].(string)
}

// CallList is Call for endpoints that return a JSON array.
func CallList(t *testing.T, srv http.Handler, method, path, token, body string) (int, []map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var out []map[string]any
	if rec.Code < 300 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: not a JSON array: %q", method, path, rec.Body.String())
		}
	}
	return rec.Code, out
}

// MustCall is Call that fails the test unless the status is want; it returns the body.
func MustCall(t *testing.T, srv http.Handler, want int, method, path, token, body string) map[string]any {
	t.Helper()
	status, out := Call(t, srv, method, path, token, body)
	if status != want {
		t.Fatalf("%s %s = %d %v, want %d", method, path, status, out, want)
	}
	return out
}
