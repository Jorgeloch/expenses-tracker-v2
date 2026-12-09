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
