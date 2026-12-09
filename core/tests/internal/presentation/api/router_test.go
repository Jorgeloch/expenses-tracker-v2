package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestHealth(t *testing.T) {
	ok := ts.NewServer(t, ts.ServerOptions{Health: func(context.Context) error { return nil }})
	if status, body := ts.Call(t, ok, http.MethodGet, "/healthz", "", ""); status != http.StatusOK || body["status"] != "ok" {
		t.Errorf("healthy = %d %v", status, body)
	}
	down := ts.NewServer(t, ts.ServerOptions{Health: func(context.Context) error { return errors.New("db down") }})
	if status, _ := ts.Call(t, down, http.MethodGet, "/healthz", "", ""); status != http.StatusServiceUnavailable {
		t.Errorf("unhealthy = %d", status)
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
