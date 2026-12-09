package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestExpenseFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)
	accountID := a["id"].(string)

	e := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Notebook","amount":"100.00","method":"CREDIT","date":"2026-11-20","bankAccountId":"`+accountID+`","installments":3}`)
	installments := e["installments"].([]any)
	first := installments[0].(map[string]any)
	if len(installments) != 3 || first["amount"] != "33.34" || first["competence"] != "2026-12" || e["kind"] != "PURCHASE" {
		t.Errorf("created = %v", e)
	}
	if _, hasCard := e["cardId"]; hasCard {
		t.Error("cardId should be omitted when empty")
	}
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Market","amount":"50.10","method":"CASH","date":"2026-10-02"}`)

	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/expenses", token, ""); len(list) != 2 {
		t.Errorf("list = %v", list)
	}
	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/expenses?from=2026-11-01&to=2026-11-30", token, ""); len(list) != 1 {
		t.Errorf("list by date = %v", list)
	}
	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/expenses?bankAccountId="+accountID, token, ""); len(list) != 1 {
		t.Errorf("list by account = %v", list)
	}
	if status, body := ts.Call(t, srv, http.MethodGet, "/api/v1/expenses?from=yesterday", token, ""); status != http.StatusUnprocessableEntity {
		t.Errorf("bad date = %d %v, want 422", status, body)
	}

	path := "/api/v1/expenses/" + e["id"].(string)
	ts.MustCall(t, srv, http.StatusOK, http.MethodGet, path, token, "")
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, path, token, "")
	if status, _ := ts.Call(t, srv, http.MethodGet, path, token, ""); status != http.StatusNotFound {
		t.Errorf("after delete = %d, want 404", status)
	}
}

func TestExpensesAreScopedToTheUser(t *testing.T) {
	repos := ts.NewRepositories()
	srv := ts.NewServer(t, ts.ServerOptions{Repos: repos})
	owner := ts.RegisterAndLogin(t, srv)
	e := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", owner,
		`{"description":"X","amount":"1","method":"CASH","date":"2026-10-02"}`)

	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/auth/register", "",
		`{"name":"Other","email":"other@example.com","password":"s3cret-pass"}`)
	other := ts.MustCall(t, srv, http.StatusOK, http.MethodPost, "/api/v1/auth/login", "",
		`{"email":"other@example.com","password":"s3cret-pass"}`)["token"].(string)

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		if status, _ := ts.Call(t, srv, method, "/api/v1/expenses/"+e["id"].(string), other, ""); status != http.StatusNotFound {
			t.Errorf("%s another user's expense = %d, want 404", method, status)
		}
	}
}
