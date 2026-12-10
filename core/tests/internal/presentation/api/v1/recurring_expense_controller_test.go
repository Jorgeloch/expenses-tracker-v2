package v1_test

import (
	"net/http"
	"testing"
	"time"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestRecurringExpenseFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{Clock: ts.FixedClock(2026, time.December, 8)})
	token := ts.RegisterAndLogin(t, srv)
	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)
	accountID := a["id"].(string)

	sub := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/recurring-expenses", token,
		`{"description":"Streaming","amount":"39.90","recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-01-15"},"bankAccountId":"`+accountID+`"}`)
	id := sub["id"].(string)
	if sub["bankAccountId"] != accountID {
		t.Errorf("created = %v", sub)
	}

	_, occ := ts.CallList(t, srv, http.MethodGet, "/api/v1/recurring-expenses?from=2026-01-01&to=2026-03-31", token, "")
	if len(occ) != 3 || occ[0]["bankAccountId"] != accountID {
		t.Errorf("occurrences = %v", occ)
	}

	// Price change from April on, moved off the card bill.
	next := ts.MustCall(t, srv, http.StatusOK, http.MethodPatch, "/api/v1/recurring-expenses/"+id+"?from=2026-04-01", token, `{"amount":"44.90","bankAccountId":""}`)
	if _, onCard := next["bankAccountId"]; onCard || next["amount"] != "44.90" {
		t.Errorf("new segment = %v", next)
	}
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodPut, "/api/v1/recurring-expenses/"+next["id"].(string)+"/occurrences/2026-05-15", token, `{"skipped":true}`)
	_, occ = ts.CallList(t, srv, http.MethodGet, "/api/v1/recurring-expenses?from=2026-03-01&to=2026-06-30", token, "")
	if len(occ) != 3 { // March (old), April and June (new); May skipped
		t.Errorf("occurrences after split = %v", occ)
	}

	// The account can't be deleted while a segment is charged to it.
	if status, _ := ts.Call(t, srv, http.MethodDelete, "/api/v1/bank-accounts/"+accountID, token, ""); status != http.StatusConflict {
		t.Errorf("delete account = %d, want 409", status)
	}
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, "/api/v1/recurring-expenses/"+id, token, "")
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, "/api/v1/bank-accounts/"+accountID, token, "")
}

func TestRecurringExpenseTags(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	lu := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Luiza","isPerson":true}`)["id"].(string)

	r := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/recurring-expenses", token,
		`{"description":"Rent","amount":"1500.00","recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-06-10"}}`)
	path := "/api/v1/recurring-expenses/" + r["id"].(string) + "/tags"
	if got := ts.MustCall(t, srv, http.StatusOK, http.MethodPut, path, token, `{"tags":[{"tagId":"`+lu+`","share":{"amount":"700.00"}}]}`); len(got["tags"].([]any)) != 1 {
		t.Errorf("set = %v", got)
	}
	if status, _ := ts.Call(t, srv, http.MethodPut, path, token, `{"tags":[{"tagId":"`+lu+`","share":{"amount":"2000.00"}}]}`); status != http.StatusUnprocessableEntity {
		t.Errorf("a share above the amount = %d, want 422", status)
	}
	_, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/recurring-expenses?from=2026-06-01&to=2026-07-31&tags="+lu, token, "")
	if len(list) != 2 || len(list[0]["tags"].([]any)) != 1 {
		t.Errorf("occurrences carry the series' tags: %v", list)
	}
	if status, _ := ts.Call(t, srv, http.MethodPatch, "/api/v1/recurring-expenses/"+r["id"].(string), token, `{"amount":"100.00","from":"2026-08-10"}`); status != http.StatusUnprocessableEntity {
		t.Errorf("an amount below the share = %d, want 422", status)
	}
}

func TestRecurringExpenseTagFilters(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"A"}`)["id"].(string)
	b := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"B"}`)["id"].(string)
	mk := func(name string) string {
		return ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/recurring-expenses", token,
			`{"description":"`+name+`","amount":"10.00","recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-06-10"}}`)["id"].(string)
	}
	first, second := mk("First"), mk("Second")
	ts.MustCall(t, srv, http.StatusOK, http.MethodPut, "/api/v1/recurring-expenses/"+first+"/tags", token, `{"tags":[{"tagId":"`+a+`"},{"tagId":"`+b+`"}]}`)
	ts.MustCall(t, srv, http.StatusOK, http.MethodPut, "/api/v1/recurring-expenses/"+second+"/tags", token, `{"tags":[{"tagId":"`+a+`"}]}`)

	base := "/api/v1/recurring-expenses?from=2026-06-01&to=2026-07-31"
	count := func(q string) int {
		status, page := ts.CallPage(t, srv, http.MethodGet, base+q, token, "")
		if status != http.StatusOK {
			t.Fatalf("%s = %d", q, status)
		}
		return page.TotalItems
	}
	if n := count("&tags=" + a); n != 4 {
		t.Errorf("tag A = %d occurrences, want 4", n)
	}
	if n := count("&tags=" + b); n != 2 {
		t.Errorf("tag B = %d, want 2", n)
	}
	if n := count("&tags=" + a + "," + b + "&tagMatch=all"); n != 2 {
		t.Errorf("A and B = %d, want 2", n)
	}
	for _, q := range []string{"&tags=nope", "&tags=" + a + "&tagMatch=bad"} {
		if status, _ := ts.Call(t, srv, http.MethodGet, base+q, token, ""); status != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, want 422", q, status)
		}
	}
}
