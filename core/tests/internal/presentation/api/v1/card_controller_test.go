package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCardFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)
	cardsPath := "/api/v1/bank-accounts/" + a["id"].(string) + "/cards"

	c := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, cardsPath, token, `{"lastDigits":"9420","nickname":"Virtual"}`)
	if c["bankAccountId"] != a["id"] || c["lastDigits"] != "9420" {
		t.Errorf("created = %v", c)
	}
	if status, body := ts.Call(t, srv, http.MethodPost, cardsPath, token, `{"lastDigits":"9420"}`); status != http.StatusConflict {
		t.Errorf("duplicate digits = %d %v, want 409", status, body)
	}
	if status, body := ts.Call(t, srv, http.MethodPost, cardsPath, token, `{"lastDigits":"94"}`); status != http.StatusUnprocessableEntity {
		t.Errorf("short digits = %d %v, want 422", status, body)
	}

	cardPath := "/api/v1/cards/" + c["id"].(string)
	if got := ts.MustCall(t, srv, http.StatusOK, http.MethodPatch, cardPath, token, `{"nickname":"Physical"}`); got["nickname"] != "Physical" {
		t.Errorf("patched = %v", got)
	}
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, cardPath, token, "")
	if status, list := ts.CallList(t, srv, http.MethodGet, cardsPath, token, ""); status != http.StatusOK || len(list) != 0 {
		t.Errorf("list after delete = %d %v", status, list)
	}
}
