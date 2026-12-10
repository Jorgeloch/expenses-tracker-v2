package v1_test

import (
	"net/http"
	"testing"
	"time"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestIncomeFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{Clock: ts.FixedClock(2026, time.December, 8)})
	token := ts.RegisterAndLogin(t, srv)

	salary := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", token,
		`{"description":"Salary","amount":"5000","recurring":true,"recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-01-05"}}`)
	id := salary["id"].(string)
	if _, hasDate := salary["date"]; hasDate || salary["recurrence"].(map[string]any)["start"] != "2026-01-05" {
		t.Errorf("created = %v", salary)
	}
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", token,
		`{"description":"Bonus","amount":"300","recurring":false,"date":"2026-03-20"}`)

	_, occ := ts.CallList(t, srv, http.MethodGet, "/api/v1/incomes?from=2026-03-01&to=2026-03-31", token, "")
	if len(occ) != 2 || occ[0]["date"] != "2026-03-05" || occ[1]["description"] != "Bonus" {
		t.Errorf("March = %v", occ)
	}
	if status, body := ts.Call(t, srv, http.MethodGet, "/api/v1/incomes", token, ""); status != http.StatusUnprocessableEntity {
		t.Errorf("no range = %d %v, want 422", status, body)
	}

	// Override one occurrence, then clear it.
	occPath := "/api/v1/incomes/" + id + "/occurrences/2026-03-05"
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodPut, occPath, token, `{"amount":"6200"}`)
	_, occ = ts.CallList(t, srv, http.MethodGet, "/api/v1/incomes?from=2026-03-05&to=2026-03-05", token, "")
	if len(occ) != 1 || occ[0]["amount"] != "6200.00" || occ[0]["overridden"] != true {
		t.Errorf("overridden March = %v", occ)
	}
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, occPath, token, "")
	if status, _ := ts.Call(t, srv, http.MethodPut, "/api/v1/incomes/"+id+"/occurrences/2026-03-06", token, `{"skipped":true}`); status != http.StatusUnprocessableEntity {
		t.Errorf("not an occurrence = %d, want 422", status)
	}

	// The series has started (today is 2026-12-08): in place is refused, from a date works.
	if status, _ := ts.Call(t, srv, http.MethodPatch, "/api/v1/incomes/"+id, token, `{"amount":"5500"}`); status != http.StatusUnprocessableEntity {
		t.Errorf("in-place change of a started series = %d, want 422", status)
	}
	next := ts.MustCall(t, srv, http.StatusOK, http.MethodPatch, "/api/v1/incomes/"+id+"?from=2026-04-01", token, `{"amount":"5500"}`)
	if next["id"] == id || next["seriesId"] != salary["seriesId"] || next["amount"] != "5500.00" {
		t.Errorf("new segment = %v", next)
	}
	if _, series := ts.CallList(t, srv, http.MethodGet, "/api/v1/incomes/"+id+"/series", token, ""); len(series) != 2 {
		t.Errorf("series = %v", series)
	}

	stopped := ts.MustCall(t, srv, http.StatusOK, http.MethodPost, "/api/v1/incomes/"+next["id"].(string)+"/stop", token, `{"end":"2026-06-30"}`)
	if stopped["recurrence"].(map[string]any)["end"] != "2026-06-30" {
		t.Errorf("stopped = %v", stopped)
	}

	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, "/api/v1/incomes/"+id, token, "")
	if _, occ := ts.CallList(t, srv, http.MethodGet, "/api/v1/incomes?from=2026-01-01&to=2026-12-31", token, ""); len(occ) != 1 {
		t.Errorf("only the bonus should be left, got %v", occ)
	}
}

func TestIncomeTags(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	work := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Work"}`)["id"].(string)
	lu := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Luiza","isPerson":true}`)["id"].(string)

	in := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", token,
		`{"description":"Salary","amount":"5000.00","recurring":true,"recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-06-05"}}`)
	if tags, ok := in["tags"].([]any); !ok || len(tags) != 0 {
		t.Errorf("tags must be [] when there are none: %v", in["tags"])
	}
	path := "/api/v1/incomes/" + in["id"].(string) + "/tags"
	if got := ts.MustCall(t, srv, http.StatusOK, http.MethodPut, path, token, `{"tags":[{"tagId":"`+work+`"}]}`); len(got["tags"].([]any)) != 1 {
		t.Errorf("set = %v", got)
	}
	if status, _ := ts.Call(t, srv, http.MethodPut, path, token, `{"tags":[{"tagId":"`+lu+`","share":{"percent":"10"}}]}`); status != http.StatusUnprocessableEntity {
		t.Errorf("a share on an income = %d, want 422", status)
	}
	_, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/incomes?from=2026-06-01&to=2026-07-31&tags="+work, token, "")
	if len(list) != 2 || len(list[0]["tags"].([]any)) != 1 {
		t.Errorf("occurrences carry the series' tags: %v", list)
	}
	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/incomes?from=2026-06-01&to=2026-07-31&tags="+lu, token, ""); len(list) != 0 {
		t.Errorf("filter = %v", list)
	}
}

func TestIncomeTagFilters(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"A"}`)["id"].(string)
	b := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"B"}`)["id"].(string)
	mk := func(name string) string {
		return ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", token,
			`{"description":"`+name+`","amount":"10.00","recurring":true,"recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-06-05"}}`)["id"].(string)
	}
	first, second := mk("First"), mk("Second")
	ts.MustCall(t, srv, http.StatusOK, http.MethodPut, "/api/v1/incomes/"+first+"/tags", token, `{"tags":[{"tagId":"`+a+`"},{"tagId":"`+b+`"}]}`)
	ts.MustCall(t, srv, http.StatusOK, http.MethodPut, "/api/v1/incomes/"+second+"/tags", token, `{"tags":[{"tagId":"`+a+`"}]}`)

	base := "/api/v1/incomes?from=2026-06-01&to=2026-07-31"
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
