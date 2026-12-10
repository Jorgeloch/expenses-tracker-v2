package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListingsRejectExplicitZeroPages(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	for _, path := range []string{
		"/api/v1/expenses?page=0", "/api/v1/expenses?pageSize=0",
		"/api/v1/receivables?pageSize=0", "/api/v1/receivables?page=0",
		"/api/v1/tags?pageSize=0", "/api/v1/reports/tags?pageSize=0",
	} {
		if status, body := ts.Call(t, srv, http.MethodGet, path, token, ""); status != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d %v, want 422", path, status, body)
		}
	}
	for _, path := range []string{"/api/v1/expenses?page=abc", "/api/v1/tags?pageSize=x"} {
		if status, _ := ts.Call(t, srv, http.MethodGet, path, token, ""); status != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", path, status)
		}
	}
	for _, path := range []string{"/api/v1/expenses", "/api/v1/tags", "/api/v1/receivables", "/api/v1/reports/tags"} {
		status, page := ts.CallPage(t, srv, http.MethodGet, path, token, "")
		if status != http.StatusOK || page.Page != 1 || page.PageSize != 20 {
			t.Errorf("%s without parameters = %d %+v, want 200, page 1, size 20", path, status, page)
		}
	}
}
