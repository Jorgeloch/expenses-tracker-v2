package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func ruleBody(tagID, text string) string {
	return `{"name":"rule ` + text + `","appliesTo":"ANY","conditions":{"description":{"op":"CONTAINS","value":"` + text + `"}},"actions":[{"tagId":"` + tagID + `"}]}`
}

func TestTagRuleFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	tag := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Transport"}`)
	tagID := tag["id"].(string)

	rule := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tag-rules", token, ruleBody(tagID, "uber"))
	if rule["name"] != "rule uber" || rule["enabled"] != true || len(rule["actions"].([]any)) != 1 {
		t.Errorf("created = %v", rule)
	}
	if status, body := ts.Call(t, srv, http.MethodPost, "/api/v1/tag-rules", token, `{"name":"empty","conditions":{},"actions":[]}`); status != http.StatusUnprocessableEntity {
		t.Errorf("a rule without conditions = %d %v, want 422", status, body)
	}
	if status, body := ts.Call(t, srv, http.MethodPost, "/api/v1/tag-rules", token, ruleBody("0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c20", "x")); status != http.StatusUnprocessableEntity {
		t.Errorf("an unknown tag = %d %v, want 422", status, body)
	}
	if status, _ := ts.Call(t, srv, http.MethodPost, "/api/v1/tag-rules", token, `{`); status != http.StatusBadRequest {
		t.Errorf("malformed JSON = %d, want 400", status)
	}
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tag-rules", token, ruleBody(tagID, "99"))

	if status, page := ts.CallPage(t, srv, http.MethodGet, "/api/v1/tag-rules?pageSize=1", token, ""); status != http.StatusOK || len(page.Items) != 1 || page.TotalItems != 2 || page.TotalPages != 2 {
		t.Errorf("page = %+v", page)
	}

	path := "/api/v1/tag-rules/" + rule["id"].(string)
	ts.MustCall(t, srv, http.StatusOK, http.MethodGet, path, token, "")
	if got := ts.MustCall(t, srv, http.StatusOK, http.MethodPatch, path, token, `{"enabled":false}`); got["enabled"] != false {
		t.Errorf("updated = %v", got)
	}
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, path, token, "")
	if status, _ := ts.Call(t, srv, http.MethodGet, path, token, ""); status != http.StatusNotFound {
		t.Errorf("after delete = %d, want 404", status)
	}
}

func TestApplyTagRulesTagsExistingItems(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	tag := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Transport"}`)
	tagID := tag["id"].(string)
	uber := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Uber trip","amount":"20.00","method":"CASH","date":"2026-10-02"}`)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Market","amount":"50.00","method":"CASH","date":"2026-10-03"}`)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tag-rules", token, ruleBody(tagID, "uber"))

	// "apply" is a route of its own, not a rule ID.
	got := ts.MustCall(t, srv, http.StatusOK, http.MethodPost, "/api/v1/tag-rules/apply", token, `{}`)
	if got["added"] != float64(1) || got["updated"] != float64(0) || got["removed"] != float64(0) {
		t.Errorf("apply = %v", got)
	}
	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/expenses?tags="+tagID, token, ""); len(list) != 1 || list[0]["id"] != uber["id"] {
		t.Errorf("filtered = %v", list)
	}
	if status, _ := ts.Call(t, srv, http.MethodPost, "/api/v1/tag-rules/apply", token, `{"from":"yesterday"}`); status != http.StatusUnprocessableEntity {
		t.Errorf("bad date = %d, want 422", status)
	}
}
