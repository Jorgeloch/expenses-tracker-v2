package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// The health check is for load balancers, outside the API: it isn't wrapped in the envelope.
func TestHealth(t *testing.T) {
	ok := ts.NewServer(t, ts.ServerOptions{Health: func(context.Context) error { return nil }})
	if status, body := ts.Send(t, ok, http.MethodGet, "/healthz", "", ""); status != http.StatusOK || string(body) != `{"status":"ok"}` {
		t.Errorf("healthy = %d %s", status, body)
	}
	down := ts.NewServer(t, ts.ServerOptions{Health: func(context.Context) error { return errors.New("db down") }})
	if status, _ := ts.Send(t, down, http.MethodGet, "/healthz", "", ""); status != http.StatusServiceUnavailable {
		t.Errorf("unhealthy = %d", status)
	}
}

func TestUnknownRoutesUseTheErrorEnvelope(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	for path, want := range map[string]struct {
		method string
		status int
		code   string
	}{
		"/api/v1/nothing-here": {http.MethodGet, http.StatusNotFound, "not_found"},
		"/api/v1/auth/login":   {http.MethodGet, http.StatusMethodNotAllowed, "method_not_allowed"},
	} {
		status, body := ts.Call(t, srv, want.method, path, "", "")
		if status != want.status || ts.ErrorCode(body) != want.code {
			t.Errorf("%s %s = %d %v, want %d %s", want.method, path, status, body, want.status, want.code)
		}
	}
}

func TestSwaggerUIServed(t *testing.T) {
	get := func(opts ts.ServerOptions, path string) int {
		rec := httptest.NewRecorder()
		ts.NewServer(t, opts).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec.Code
	}
	for _, path := range []string{"/swagger/v1/doc.json", "/swagger/v1/index.html"} {
		if status := get(ts.ServerOptions{Docs: true}, path); status != http.StatusOK {
			t.Errorf("GET %s = %d", path, status)
		}
	}
	if status := get(ts.ServerOptions{}, "/swagger/v1/doc.json"); status != http.StatusNotFound {
		t.Errorf("docs should be off unless ServeDocs is set, got %d", status)
	}
}
