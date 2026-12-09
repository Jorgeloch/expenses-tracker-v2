package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestReceivableRoutes(t *testing.T) {
	s := newReceivableScenario(t)

	status, page := ts.CallPage(t, s.srv, http.MethodGet, "/api/v1/receivables", s.token, "")
	if status != http.StatusOK || page.TotalItems != 1 || page.Page != 1 || page.PageSize != 20 || page.TotalPages != 1 {
		t.Fatalf("receivables = %d %+v", status, page)
	}
	r := page.Items[0]
	if r["tagId"] != s.luiza || r["name"] != "Luiza" || r["due"] != "236.84" || r["upcoming"] != "473.68" || r["repaid"] != "0.00" || r["balance"] != "236.84" {
		t.Errorf("receivable = %v", r)
	}

	status, lines := ts.CallPage(t, s.srv, http.MethodGet, "/api/v1/receivables/"+s.luiza, s.token, "")
	if status != http.StatusOK || lines.TotalItems != 3 || lines.Items[0]["installment"] != "3/3" || lines.Items[2]["status"] != "DUE" {
		t.Errorf("lines = %d %+v", status, lines)
	}
	_, upcoming := ts.CallList(t, s.srv, http.MethodGet, "/api/v1/receivables/"+s.luiza+"?status=UPCOMING&pageSize=1", s.token, "")
	if len(upcoming) != 1 {
		t.Errorf("upcoming = %v", upcoming)
	}

	// The repayment, tagged with the person, settles the balance and shows in the projection.
	before := ts.MustCall(t, s.srv, http.StatusOK, http.MethodGet, "/api/v1/projection", s.token, "")["months"].([]any)[0].(map[string]any)
	income := ts.MustCall(t, s.srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", s.token,
		`{"description":"Pix","amount":"236.84","date":"2026-12-09"}`)["id"].(string)
	ts.MustCall(t, s.srv, http.StatusOK, http.MethodPut, "/api/v1/incomes/"+income+"/tags", s.token, `{"tags":[{"tagId":"`+s.luiza+`"}]}`)
	_, page = ts.CallPage(t, s.srv, http.MethodGet, "/api/v1/receivables", s.token, "")
	if r := page.Items[0]; r["repaid"] != "236.84" || r["balance"] != "0.00" {
		t.Errorf("after the repayment = %v", r)
	}
	after := ts.MustCall(t, s.srv, http.StatusOK, http.MethodGet, "/api/v1/projection", s.token, "")["months"].([]any)[0].(map[string]any)
	if before["expenses"] != after["expenses"] || before["income"] == after["income"] {
		t.Errorf("projection before %v, after %v: expenses must stay and income rise", before, after)
	}
}

func TestReceivableRoutesErrors(t *testing.T) {
	s := newReceivableScenario(t)
	otherToken := func() string {
		_, body := ts.Call(t, s.srv, http.MethodPost, "/api/v1/auth/register", "", `{"name":"Other","email":"other@example.com","password":"s3cret-pass"}`)
		_ = body
		_, login := ts.Call(t, s.srv, http.MethodPost, "/api/v1/auth/login", "", `{"email":"other@example.com","password":"s3cret-pass"}`)
		return login["token"].(string)
	}()

	for name, path := range map[string]string{
		"another user's tag": "/api/v1/receivables/" + s.luiza,
	} {
		if status, _ := ts.Call(t, s.srv, http.MethodGet, path, otherToken, ""); status != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", name, status)
		}
	}
	for name, path := range map[string]string{
		"non-person tag": "/api/v1/receivables/" + s.trip,
		"malformed ID":   "/api/v1/receivables/nope",
	} {
		if status, _ := ts.Call(t, s.srv, http.MethodGet, path, s.token, ""); status != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", name, status)
		}
	}
	for _, path := range []string{
		"/api/v1/receivables/" + s.luiza + "?status=bad",
		"/api/v1/receivables/" + s.luiza + "?from=2027-02&to=2027-01",
		"/api/v1/receivables?pageSize=500",
	} {
		if status, _ := ts.Call(t, s.srv, http.MethodGet, path, s.token, ""); status != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, want 422", path, status)
		}
	}
	for _, path := range []string{"/api/v1/receivables", "/api/v1/receivables/" + s.luiza} {
		if status, _ := ts.Call(t, s.srv, http.MethodGet, path, "", ""); status != http.StatusUnauthorized {
			t.Errorf("%s without a token = %d, want 401", path, status)
		}
	}
}

// The optional keys are left out of the JSON, never written as null.
func TestReceivableLinesOmitOptionalKeys(t *testing.T) {
	s := newReceivableScenario(t)
	tagWith := func(path, id string) {
		ts.MustCall(t, s.srv, http.StatusOK, http.MethodPut, path+id+"/tags", s.token, `{"tags":[{"tagId":"`+s.luiza+`"}]}`)
	}
	cash := ts.MustCall(t, s.srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", s.token,
		`{"description":"Dinner","amount":"50.00","method":"CASH","date":"2026-12-01"}`)["id"].(string)
	tagWith("/api/v1/expenses/", cash)
	recurring := ts.MustCall(t, s.srv, http.StatusCreated, http.MethodPost, "/api/v1/recurring-expenses", s.token,
		`{"description":"Streaming","amount":"40.00","recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-12-02"}}`)["id"].(string)
	tagWith("/api/v1/recurring-expenses/", recurring)
	income := ts.MustCall(t, s.srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", s.token,
		`{"description":"Pix","amount":"10.00","date":"2026-12-03"}`)["id"].(string)
	tagWith("/api/v1/incomes/", income)

	status, page := ts.CallPage(t, s.srv, http.MethodGet, "/api/v1/receivables/"+s.luiza+"?pageSize=100", s.token, "")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	seen := map[string]bool{}
	for _, l := range page.Items {
		desc := l["description"].(string)
		has := func(key string) bool { _, ok := l[key]; return ok }
		switch desc {
		case "Dinner":
			seen[desc] = true
			if has("installment") || has("seriesId") || has("share") {
				t.Errorf("cash line has optional keys: %v", l)
			}
		case "Streaming":
			seen[desc] = true
			if has("installment") || has("share") || !has("seriesId") {
				t.Errorf("recurring line: %v", l)
			}
		case "Pix":
			seen[desc] = true
			if has("installment") || has("share") || has("seriesId") {
				t.Errorf("repayment line has optional keys: %v", l)
			}
		case "Phone":
			if l["installment"] == "1/3" {
				seen[desc] = true
			}
		}
	}
	for _, d := range []string{"Dinner", "Streaming", "Pix", "Phone"} {
		if !seen[d] {
			t.Errorf("no checked %s line", d)
		}
	}
}
