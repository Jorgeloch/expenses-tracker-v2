package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestBankAccountFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token,
		`{"bankCode":"nubank","nickname":"Personal","closingDay":1,"dueDay":9}`)
	id := a["id"].(string)
	if a["bankCode"] != "nubank" || a["closingDay"] != float64(1) {
		t.Errorf("created = %v", a)
	}

	if status, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/bank-accounts", token, ""); status != http.StatusOK || len(list) != 1 {
		t.Errorf("list = %d %v", status, list)
	}
	got := ts.MustCall(t, srv, http.StatusOK, http.MethodPatch, "/api/v1/bank-accounts/"+id, token, `{"nickname":"PJ"}`)
	if got["nickname"] != "PJ" || got["dueDay"] != float64(9) {
		t.Errorf("patched = %v", got)
	}
	ts.MustCall(t, srv, http.StatusOK, http.MethodGet, "/api/v1/bank-accounts/"+id, token, "")
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, "/api/v1/bank-accounts/"+id, token, "")

	status, body := ts.Call(t, srv, http.MethodGet, "/api/v1/bank-accounts/"+id, token, "")
	if status != http.StatusNotFound || ts.ErrorCode(body) != "not_found" {
		t.Errorf("after delete = %d %v", status, body)
	}
}

func TestBankAccountErrors(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	for name, tt := range map[string]struct {
		method, path, body string
		status             int
	}{
		"unknown bank":   {http.MethodPost, "/api/v1/bank-accounts", `{"bankCode":"itau","closingDay":1,"dueDay":9}`, http.StatusUnprocessableEntity},
		"missing days":   {http.MethodPost, "/api/v1/bank-accounts", `{"bankCode":"nubank"}`, http.StatusUnprocessableEntity},
		"malformed JSON": {http.MethodPost, "/api/v1/bank-accounts", `{"bankCode":`, http.StatusBadRequest},
		"malformed ID":   {http.MethodGet, "/api/v1/bank-accounts/not-a-uuid", "", http.StatusNotFound},
	} {
		if status, body := ts.Call(t, srv, tt.method, tt.path, token, tt.body); status != tt.status {
			t.Errorf("%s = %d %v, want %d", name, status, body, tt.status)
		}
	}
}

func TestDeleteBankAccountWithExpensesIs409(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"X","amount":"10.00","method":"CREDIT","date":"2026-11-20","bankAccountId":"`+a["id"].(string)+`"}`)

	status, body := ts.Call(t, srv, http.MethodDelete, "/api/v1/bank-accounts/"+a["id"].(string), token, "")
	if status != http.StatusConflict || ts.ErrorCode(body) != "conflict" {
		t.Errorf("delete = %d %v, want 409", status, body)
	}
}
