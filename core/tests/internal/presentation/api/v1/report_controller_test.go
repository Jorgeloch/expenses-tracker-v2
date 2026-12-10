package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestTagReportRoute(t *testing.T) {
	s := newReceivableScenario(t)

	status, page := ts.CallPage(t, s.srv, http.MethodGet, "/api/v1/reports/tags?from=2026-12&to=2026-12", s.token, "")
	if status != http.StatusOK || page.TotalItems != 2 || page.Page != 1 || page.PageSize != 20 || len(page.Items) != 2 {
		t.Fatalf("report = %d %+v", status, page)
	}
	// By name: Luiza, Trip; the December installment carries both tags.
	for i, name := range []string{"Luiza", "Trip"} {
		it := page.Items[i]
		if it["name"] != name || it["expenses"] != "236.84" || it["incomes"] != "0.00" || it["isPerson"] != (name == "Luiza") {
			t.Errorf("item %d = %v", i, it)
		}
	}
	// The default range is the current month.
	if _, def := ts.CallPage(t, s.srv, http.MethodGet, "/api/v1/reports/tags", s.token, ""); def.Items[1]["expenses"] != "236.84" {
		t.Errorf("default range = %+v", def.Items)
	}
}

func TestTagReportRouteErrors(t *testing.T) {
	s := newReceivableScenario(t)
	for _, path := range []string{
		"/api/v1/reports/tags?to=2027-12", "/api/v1/reports/tags?from=2026-12&to=2026-11",
		"/api/v1/reports/tags?from=x", "/api/v1/reports/tags?page=0&pageSize=1000",
	} {
		if status, _ := ts.Call(t, s.srv, http.MethodGet, path, s.token, ""); status != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, want 422", path, status)
		}
	}
	if status, _ := ts.Call(t, s.srv, http.MethodGet, "/api/v1/reports/tags", "", ""); status != http.StatusUnauthorized {
		t.Errorf("without a token = %d, want 401", status)
	}
}
