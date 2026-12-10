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

// Session lifetimes of the test server (the defaults of the config).
const (
	AccessTTL      = 15 * time.Minute
	RefreshIdleTTL = 24 * time.Hour
	RefreshMaxTTL  = 7 * 24 * time.Hour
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
	// Limiters throttle the auth routes; the zero value limits nothing, so tests that
	// register many users from one address are unaffected.
	Limiters v1.Limiters
	// TrustedProxies are the proxies whose X-Forwarded-For is believed; none by default.
	TrustedProxies []string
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
	tokens := auth.JWT{Secret: []byte("0123456789abcdef0123456789abcdef"), TTL: AccessTTL}

	router, err := api.NewRouter(api.Deps{
		V1: v1.BuildDeps(repos.V1(), v1.Services{
			Hasher: PlainHasher{}, Tokens: tokens, Clock: opts.Clock, Imports: imports.Services(opts.MaxUploadBytes), Limiters: opts.Limiters,
			RefreshTokens: auth.OpaqueTokens{}, AccessTTL: AccessTTL, RefreshIdleTTL: RefreshIdleTTL, RefreshMaxTTL: RefreshMaxTTL,
		}),
		Health:         opts.Health,
		ServeDocs:      opts.Docs,
		TrustedProxies: opts.TrustedProxies,
	})
	if err != nil {
		t.Fatal(err)
	}
	return router
}

// Envelope is a decoded response envelope (see shared.Response).
type Envelope struct {
	Status    string          `json:"status"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	Timestamp string          `json:"timestamp"`
}

// Send sends a JSON request and returns the status and the raw body.
func Send(t *testing.T, srv http.Handler, method, path, token, body string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// CallEnvelope sends a JSON request and decodes the envelope, failing the test when the
// body isn't a valid one for the status (nil for empty bodies).
func CallEnvelope(t *testing.T, srv http.Handler, method, path, token, body string) (int, *Envelope) {
	t.Helper()
	status, raw := Send(t, srv, method, path, token, body)
	if len(raw) == 0 {
		return status, nil
	}
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("%s %s: invalid JSON %q", method, path, raw)
	}
	CheckEnvelope(t, status, env, raw)
	return status, &env
}

// CheckEnvelope fails the test unless env is a well-formed envelope for status.
func CheckEnvelope(t *testing.T, status int, env Envelope, raw []byte) {
	t.Helper()
	want := "success"
	if status >= 400 {
		want = "error"
	}
	ts, err := time.Parse(time.RFC3339, env.Timestamp)
	if env.Status != want || env.Message == "" || err != nil || ts.Location() != time.UTC {
		t.Fatalf("status %d: bad envelope %s", status, raw)
	}
}

// Call sends a JSON request and returns the envelope's data decoded into a map (nil for
// empty bodies). For errors the data is {"code": …}; see ErrorCode.
func Call(t *testing.T, srv http.Handler, method, path, token, body string) (int, map[string]any) {
	t.Helper()
	status, env := CallEnvelope(t, srv, method, path, token, body)
	if env == nil {
		return status, nil
	}
	var out map[string]any
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("%s %s: data isn't an object: %s", method, path, env.Data)
	}
	return status, out
}

// ErrorCode extracts the code of an error response's data.
func ErrorCode(data map[string]any) string {
	code, _ := data["code"].(string)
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

// CallList is Call for paginated listings: it returns the items of the page.
func CallList(t *testing.T, srv http.Handler, method, path, token, body string) (int, []map[string]any) {
	t.Helper()
	status, page := CallPage(t, srv, method, path, token, body)
	return status, page.Items
}

// Page is a decoded page of a listing (application dto.PageDTO).
type Page struct {
	Items      []map[string]any `json:"items"`
	Page       int              `json:"page"`
	PageSize   int              `json:"pageSize"`
	TotalItems int              `json:"totalItems"`
	TotalPages int              `json:"totalPages"`
}

// CallPage is Call for paginated listings: it returns the page (zero for errors).
func CallPage(t *testing.T, srv http.Handler, method, path, token, body string) (int, Page) {
	t.Helper()
	status, env := CallEnvelope(t, srv, method, path, token, body)
	var page Page
	if status < 300 && env != nil {
		if err := json.Unmarshal(env.Data, &page); err != nil || page.Items == nil {
			t.Fatalf("%s %s: data isn't a page: %s", method, path, env.Data)
		}
	}
	return status, page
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
