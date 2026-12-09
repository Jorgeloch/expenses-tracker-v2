package shared_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestRequireAuth(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	for name, tok := range map[string]string{"no token": "", "bad token": "garbage"} {
		status, body := ts.Call(t, srv, http.MethodGet, "/api/v1/me", tok, "")
		if status != http.StatusUnauthorized || ts.ErrorCode(body) != "unauthorized" {
			t.Errorf("%s: got %d %v, want 401 unauthorized", name, status, body)
		}
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/me", token, ""); status != http.StatusOK {
		t.Errorf("valid token: got %d", status)
	}
}
