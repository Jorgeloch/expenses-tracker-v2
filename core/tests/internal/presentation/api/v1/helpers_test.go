package v1_test

import (
	"net/http"
	"testing"
	"time"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// receivableScenario is the plan's acceptance example over HTTP: an account closing on the
// 8th and due on the 15th, a purchase of 710.52 in 3x on 2026-11-20 tagged with the person
// Luiza (today is 2026-12-09), and a normal tag.
type receivableScenario struct {
	srv                http.Handler
	token              string
	luiza, trip, ahead string
	expense            string
}

func newReceivableScenario(t *testing.T) receivableScenario {
	t.Helper()
	srv := ts.NewServer(t, ts.ServerOptions{Clock: ts.FixedClock(2026, time.December, 9)})
	token := ts.RegisterAndLogin(t, srv)
	s := receivableScenario{srv: srv, token: token}
	account := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":8,"dueDay":15}`)
	s.luiza = ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Luiza","isPerson":true}`)["id"].(string)
	s.trip = ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Trip"}`)["id"].(string)
	s.expense = ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Phone","amount":"710.52","method":"CREDIT","date":"2026-11-20","installments":3,"bankAccountId":"`+account["id"].(string)+`"}`)["id"].(string)
	ts.MustCall(t, srv, http.StatusOK, http.MethodPut, "/api/v1/expenses/"+s.expense+"/tags", token,
		`{"tags":[{"tagId":"`+s.luiza+`"},{"tagId":"`+s.trip+`"}]}`)
	return s
}
