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

func TestListingsArePaginated(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	for _, d := range []string{"01", "02", "03", "04", "05"} {
		ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
			`{"description":"Market `+d+`","amount":"10","method":"CASH","date":"2026-11-`+d+`"}`)
	}

	status, page := ts.CallPage(t, srv, http.MethodGet, "/api/v1/expenses?page=2&pageSize=2", token, "")
	if status != http.StatusOK || page.Page != 2 || page.PageSize != 2 || page.TotalItems != 5 || page.TotalPages != 3 ||
		len(page.Items) != 2 || page.Items[0]["description"] != "Market 03" {
		t.Errorf("page 2 = %d %+v", status, page)
	}
	if _, last := ts.CallPage(t, srv, http.MethodGet, "/api/v1/expenses?page=9", token, ""); len(last.Items) != 0 || last.TotalItems != 5 {
		t.Errorf("past the end = %+v", last)
	}
	if _, first := ts.CallPage(t, srv, http.MethodGet, "/api/v1/expenses", token, ""); first.Page != 1 || first.PageSize != 20 || len(first.Items) != 5 {
		t.Errorf("defaults = %+v", first)
	}

	for path, want := range map[string]int{
		"/api/v1/expenses?pageSize=101": http.StatusUnprocessableEntity,
		"/api/v1/expenses?page=-1":      http.StatusUnprocessableEntity,
		"/api/v1/expenses?page=abc":     http.StatusBadRequest,
	} {
		if status, body := ts.Call(t, srv, http.MethodGet, path, token, ""); status != want {
			t.Errorf("%s = %d %v, want %d", path, status, body, want)
		}
	}

	// Every listing answers with a page.
	account := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)
	income := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", token,
		`{"description":"Salary","amount":"5000","recurring":true,"recurrence":{"frequency":"WEEKLY","interval":1,"start":"2026-01-05"}}`)
	recurring := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/recurring-expenses", token,
		`{"description":"Rent","amount":"1500","recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-01-10"}}`)
	for path, total := range map[string]int{
		"/api/v1/banks?pageSize=1":                                           2,
		"/api/v1/bank-accounts":                                              1,
		"/api/v1/bank-accounts/" + account["id"].(string) + "/cards":         0,
		"/api/v1/incomes?from=2026-01-01&to=2026-12-31&pageSize=10":          52,
		"/api/v1/incomes/" + income["id"].(string) + "/series":               1,
		"/api/v1/recurring-expenses?from=2026-01-01&to=2026-12-31":           12,
		"/api/v1/recurring-expenses/" + recurring["id"].(string) + "/series": 1,
		"/api/v1/imports": 0,
	} {
		if status, page := ts.CallPage(t, srv, http.MethodGet, path, token, ""); status != http.StatusOK || page.TotalItems != total {
			t.Errorf("%s = %d, total %d, want %d", path, status, page.TotalItems, total)
		}
	}
}

func TestExpenseTags(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	lu := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Luiza","isPerson":true}`)["id"].(string)
	food := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Food"}`)["id"].(string)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tag-rules", token,
		`{"name":"market","appliesTo":"EXPENSE","conditions":{"description":{"op":"CONTAINS","value":"market"}},"actions":[{"tagId":"`+food+`"}]}`)

	e := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Market","amount":"100.00","method":"CASH","date":"2026-10-02"}`)
	tags := e["tags"].([]any)
	if len(tags) != 1 || tags[0].(map[string]any)["source"] != "RULE" {
		t.Errorf("the rule must tag the new expense: %v", e["tags"])
	}
	other := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Rent","amount":"10.00","method":"CASH","date":"2026-10-02"}`)
	if got := other["tags"]; got == nil || len(got.([]any)) != 0 {
		t.Errorf("tags must be [] when there are none: %v", got)
	}

	path := "/api/v1/expenses/" + e["id"].(string) + "/tags"
	set := ts.MustCall(t, srv, http.StatusOK, http.MethodPut, path, token,
		`{"tags":[{"tagId":"`+lu+`","share":{"percent":"50"}}]}`)
	if tags := set["tags"].([]any); len(tags) != 1 || tags[0].(map[string]any)["share"].(map[string]any)["percent"] != "50.00" {
		t.Errorf("set = %v", set["tags"])
	}
	if status, _ := ts.Call(t, srv, http.MethodPut, path, token, `{"tags":[{"tagId":"`+food+`","share":{"percent":"50"}}]}`); status != http.StatusUnprocessableEntity {
		t.Errorf("a share on a normal tag = %d, want 422", status)
	}
	if status, _ := ts.Call(t, srv, http.MethodPut, path, token, `{}`); status != http.StatusUnprocessableEntity {
		t.Errorf("missing tags = %d, want 422", status)
	}
	if status, _ := ts.Call(t, srv, http.MethodPut, "/api/v1/expenses/not-a-uuid/tags", token, `{"tags":[]}`); status != http.StatusNotFound {
		t.Errorf("malformed ID = %d, want 404", status)
	}

	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/expenses?tags="+lu, token, ""); len(list) != 1 {
		t.Errorf("filter by tag = %v", list)
	}
	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/expenses?tags="+lu+","+food+"&tagMatch=all", token, ""); len(list) != 0 {
		t.Errorf("filter all = %v", list)
	}
	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/expenses?tags="+lu+","+food+"&tagMatch=any", token, ""); len(list) != 1 {
		t.Errorf("filter any = %v", list)
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/expenses?tags="+lu+"&tagMatch=bad", token, ""); status != http.StatusUnprocessableEntity {
		t.Errorf("bad tagMatch = %d, want 422", status)
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/expenses?tags=nope", token, ""); status != http.StatusUnprocessableEntity {
		t.Errorf("bad tag ID = %d, want 422", status)
	}
}

func TestExpenseTagMatchIsCaseSensitive(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	id := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"A"}`)["id"].(string)
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/expenses?tags="+id+"&tagMatch=ANY", token, ""); status != http.StatusUnprocessableEntity {
		t.Errorf("tagMatch=ANY = %d, want 422", status)
	}
}
