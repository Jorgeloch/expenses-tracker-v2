package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListBanks(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	status, banks := ts.CallList(t, srv, http.MethodGet, "/api/v1/banks", token, "")
	if status != http.StatusOK || len(banks) != 2 || banks[1]["code"] != "nubank" {
		t.Errorf("GET /banks = %d %v", status, banks)
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/banks", "", ""); status != http.StatusUnauthorized {
		t.Errorf("without a token = %d, want 401", status)
	}
}
