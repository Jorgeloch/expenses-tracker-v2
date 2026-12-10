package v1_test

import (
	"net/http"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestTagFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	luiza := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Luiza","isPerson":true,"color":"#1a2b3c"}`)
	if luiza["name"] != "Luiza" || luiza["isPerson"] != true || luiza["id"] == "" {
		t.Errorf("created = %v", luiza)
	}
	if status, body := ts.Call(t, srv, http.MethodPost, "/api/v1/tags", token, `{"name":"luiza"}`); status != http.StatusConflict {
		t.Errorf("duplicate name = %d %v, want 409", status, body)
	}
	if status, body := ts.Call(t, srv, http.MethodPost, "/api/v1/tags", token, `{"name":""}`); status != http.StatusUnprocessableEntity {
		t.Errorf("empty name = %d %v, want 422", status, body)
	}
	if status, _ := ts.Call(t, srv, http.MethodPost, "/api/v1/tags", token, `{`); status != http.StatusBadRequest {
		t.Errorf("malformed JSON = %d, want 400", status)
	}
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Groceries"}`)

	status, page := ts.CallPage(t, srv, http.MethodGet, "/api/v1/tags?pageSize=1", token, "")
	if status != http.StatusOK || len(page.Items) != 1 || page.TotalItems != 2 || page.TotalPages != 2 {
		t.Errorf("page = %+v", page)
	}
	if _, people := ts.CallList(t, srv, http.MethodGet, "/api/v1/tags?person=true", token, ""); len(people) != 1 || people[0]["name"] != "Luiza" {
		t.Errorf("person filter = %v", people)
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/tags?person=maybe", token, ""); status != http.StatusUnprocessableEntity {
		t.Errorf("bad person filter = %d, want 422", status)
	}

	path := "/api/v1/tags/" + luiza["id"].(string)
	ts.MustCall(t, srv, http.StatusOK, http.MethodGet, path, token, "")
	if got := ts.MustCall(t, srv, http.StatusOK, http.MethodPatch, path, token, `{"name":"Lu"}`); got["name"] != "Lu" || got["isPerson"] != true {
		t.Errorf("updated = %v", got)
	}
	if status, _ := ts.Call(t, srv, http.MethodPatch, path, token, `{"name":"Groceries"}`); status != http.StatusConflict {
		t.Errorf("rename to a taken name = %d, want 409", status)
	}
	ts.MustCall(t, srv, http.StatusNoContent, http.MethodDelete, path, token, "")
	if status, _ := ts.Call(t, srv, http.MethodGet, path, token, ""); status != http.StatusNotFound {
		t.Errorf("after delete = %d, want 404", status)
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/tags/not-a-uuid", token, ""); status != http.StatusNotFound {
		t.Errorf("malformed ID = %d, want 404", status)
	}
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/tags", "", ""); status != http.StatusUnauthorized {
		t.Errorf("no token = %d, want 401", status)
	}
}

func TestTagsAreScopedToTheUser(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	owner := ts.RegisterAndLogin(t, srv)
	tag := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", owner, `{"name":"Mine"}`)

	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/auth/register", "",
		`{"name":"Other","email":"other@example.com","password":"s3cret-pass"}`)
	other := ts.MustCall(t, srv, http.StatusOK, http.MethodPost, "/api/v1/auth/login", "",
		`{"email":"other@example.com","password":"s3cret-pass"}`)["token"].(string)
	path := "/api/v1/tags/" + tag["id"].(string)
	if status, _ := ts.Call(t, srv, http.MethodGet, path, other, ""); status != http.StatusNotFound {
		t.Errorf("another user's tag = %d, want 404", status)
	}
	if _, list := ts.CallList(t, srv, http.MethodGet, "/api/v1/tags", other, ""); len(list) != 0 {
		t.Errorf("another user's list = %v", list)
	}
	// Names are unique per user, not globally.
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", other, `{"name":"Mine"}`)
}
