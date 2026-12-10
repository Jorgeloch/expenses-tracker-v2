package v1_test

import (
	"net/http"
	"testing"
	"time"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestProjectionRoutes(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{Clock: ts.FixedClock(2026, time.December, 8)})
	token := ts.RegisterAndLogin(t, srv)

	account := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token,
		`{"bankCode":"nubank","closingDay":8,"dueDay":15}`)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", token,
		`{"description":"Salary","amount":"5000","recurring":true,"recurrence":{"frequency":"MONTHLY","interval":1,"start":"2026-11-05"}}`)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Phone","amount":"300","method":"CREDIT","date":"2026-12-20","installments":3,"bankAccountId":"`+account["id"].(string)+`"}`)

	got := ts.MustCall(t, srv, http.StatusOK, http.MethodGet, "/api/v1/projection", token, "")
	months := got["months"].([]any)
	if len(months) != 1 || months[0].(map[string]any)["competence"] != "2026-12" || months[0].(map[string]any)["status"] != "CURRENT" {
		t.Errorf("default projection = %v", got)
	}
	if b := got["bounds"].(map[string]any); b["first"] != "2026-11" || b["last"] != "2027-11" {
		t.Errorf("bounds = %v", b)
	}

	page := ts.MustCall(t, srv, http.StatusOK, http.MethodGet, "/api/v1/projection?from=2026-11&to=2027-11&limit=6", token, "")
	if p := page["page"].(map[string]any); p["from"] != "2026-11" || p["to"] != "2027-04" || p["next"] != "2027-05" {
		t.Errorf("page = %v", p)
	}
	feb := page["months"].([]any)[3].(map[string]any)
	if feb["competence"] != "2027-02" || feb["expenses"] != "100.00" || feb["balance"] != "19800.00" {
		t.Errorf("February = %v", feb)
	}
	bills := feb["breakdown"].(map[string]any)["expenses"].(map[string]any)["bills"].([]any)
	if len(bills) != 1 || bills[0].(map[string]any)["total"] != "100.00" {
		t.Errorf("February bills = %v", bills)
	}

	month := ts.MustCall(t, srv, http.StatusOK, http.MethodGet, "/api/v1/projection/2027-01", token, "")
	items := month["items"].([]any)
	if len(items) != 2 || month["summary"].(map[string]any)["competence"] != "2027-01" {
		t.Errorf("January = %v", month)
	}
	// Ordered by date: the installment keeps its purchase date (Dec 20), before the salary.
	if first := items[0].(map[string]any); first["kind"] != "INSTALLMENT" || first["amount"] != "-100.00" || first["installment"] != "1/3" {
		t.Errorf("first item = %v", first)
	}

	for _, path := range []string{
		"/api/v1/projection?from=2027-01&to=2026-12",
		"/api/v1/projection?limit=30",
		"/api/v1/projection/2027-12",
		"/api/v1/projection/2026-1",
	} {
		if status, body := ts.Call(t, srv, http.MethodGet, path, token, ""); status != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d %v, want 422", path, status, body)
		}
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/projection", "", ""); status != http.StatusUnauthorized {
		t.Errorf("without a token = %d, want 401", status)
	}
}

func TestProjectionIgnoresReceivableTagging(t *testing.T) {
	s := newReceivableScenario(t)
	month := func() map[string]any {
		return ts.MustCall(t, s.srv, http.StatusOK, http.MethodGet, "/api/v1/projection", s.token, "")["months"].([]any)[0].(map[string]any)
	}
	tagged := month()
	ts.MustCall(t, s.srv, http.StatusOK, http.MethodPut, "/api/v1/expenses/"+s.expense+"/tags", s.token, `{"tags":[]}`)
	if untagged := month(); untagged["expenses"] != tagged["expenses"] || untagged["income"] != tagged["income"] {
		t.Errorf("tagging an expense for a person changed the projection: %v vs %v", tagged, untagged)
	}
	ts.MustCall(t, s.srv, http.StatusOK, http.MethodPut, "/api/v1/expenses/"+s.expense+"/tags", s.token, `{"tags":[{"tagId":"`+s.luiza+`"}]}`)
	ts.MustCall(t, s.srv, http.StatusCreated, http.MethodPost, "/api/v1/incomes", s.token, `{"description":"Pix","amount":"236.84","date":"2026-12-09"}`)
	repaid := month()
	if repaid["expenses"] != tagged["expenses"] || repaid["income"] != "236.84" {
		t.Errorf("a repayment is an income of the month: %v", repaid)
	}
}

func TestProjectionLimitZeroIsRejected(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{Clock: ts.FixedClock(2026, time.December, 8)})
	token := ts.RegisterAndLogin(t, srv)
	for path, want := range map[string]int{
		"/api/v1/projection?limit=0":   http.StatusUnprocessableEntity,
		"/api/v1/projection?limit=25":  http.StatusUnprocessableEntity,
		"/api/v1/projection?limit=abc": http.StatusBadRequest,
		"/api/v1/projection":           http.StatusOK,
		"/api/v1/projection?limit=24":  http.StatusOK,
	} {
		if status, body := ts.Call(t, srv, http.MethodGet, path, token, ""); status != want {
			t.Errorf("%s = %d %v, want %d", path, status, body, want)
		}
	}
}
