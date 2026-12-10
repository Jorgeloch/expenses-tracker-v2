package v1_test

import (
	"net/http"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUserFlow(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	status, body := ts.Call(t, srv, http.MethodPatch, "/api/v1/me", token, `{"name":"Jorge Loch"}`)
	if status != http.StatusOK || body["name"] != "Jorge Loch" {
		t.Fatalf("patch me = %d %v", status, body)
	}

	status, body = ts.Call(t, srv, http.MethodGet, "/api/v1/me", token, "")
	if status != http.StatusOK || body["email"] != "jorge@example.com" || body["name"] != "Jorge Loch" {
		t.Fatalf("get me = %d %v", status, body)
	}
	if _, leaked := body["passwordHash"]; leaked {
		t.Error("password hash must never be returned")
	}

	if status, _ = ts.Call(t, srv, http.MethodDelete, "/api/v1/me", token, ""); status != http.StatusNoContent {
		t.Fatalf("delete me = %d", status)
	}
	if status, body = ts.Call(t, srv, http.MethodGet, "/api/v1/me", token, ""); status != http.StatusUnauthorized {
		t.Errorf("get me after delete = %d %v, want 401", status, body)
	}
}

func TestUserErrorResponses(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	tests := []struct {
		name, method, path, token, body string
		status                          int
		code                            string
	}{
		{"duplicate email", http.MethodPost, "/api/v1/auth/register", "", `{"name":"Jorge","email":"jorge@example.com","password":"s3cret-pass"}`, http.StatusConflict, "conflict"},
		{"weak password", http.MethodPost, "/api/v1/auth/register", "", `{"name":"A","email":"a@b.com","password":"x"}`, http.StatusUnprocessableEntity, "validation_error"},
		{"missing name", http.MethodPost, "/api/v1/auth/register", "", `{"email":"a@b.com","password":"s3cret-pass"}`, http.StatusUnprocessableEntity, "validation_error"},
		{"malformed JSON", http.MethodPost, "/api/v1/auth/register", "", `{"name":`, http.StatusBadRequest, "bad_request"},
		{"wrong password", http.MethodPost, "/api/v1/auth/login", "", `{"email":"jorge@example.com","password":"nope-nope"}`, http.StatusUnauthorized, "unauthorized"},
		{"empty name", http.MethodPatch, "/api/v1/me", token, `{"name":""}`, http.StatusUnprocessableEntity, "validation_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := ts.Call(t, srv, tt.method, tt.path, tt.token, tt.body)
			if status != tt.status || ts.ErrorCode(body) != tt.code {
				t.Errorf("got %d %v, want %d %s", status, body, tt.status, tt.code)
			}
		})
	}
}

func TestDeleteMeRevokesEverything(t *testing.T) {
	repos := ts.NewRepositories()
	srv := ts.NewServer(t, ts.ServerOptions{Repos: repos})
	token := ts.RegisterAndLogin(t, srv)

	account := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","nickname":"Mine","closingDay":8,"dueDay":15}`)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/expenses", token,
		`{"description":"Phone","amount":"100.00","method":"CREDIT","date":"2026-11-20","installments":2,"bankAccountId":"`+account["id"].(string)+`"}`)
	ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/tags", token, `{"name":"Luiza","isPerson":true}`)

	if status, _ := ts.Call(t, srv, http.MethodDelete, "/api/v1/me", token, ""); status != http.StatusNoContent {
		t.Fatalf("delete me = %d", status)
	}

	for _, tt := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/expenses", ""},
		{http.MethodGet, "/api/v1/tags", ""},
		{http.MethodPost, "/api/v1/tags", `{"name":"New"}`},
		{http.MethodGet, "/api/v1/receivables", ""},
		{http.MethodGet, "/api/v1/projection", ""},
		{http.MethodGet, "/api/v1/imports/0197d0b2-7c1e-7a3a-8f6e-1d2c3b4a5f60/events", ""},
		{http.MethodDelete, "/api/v1/me", ""},
	} {
		status, body := ts.Call(t, srv, tt.method, tt.path, token, tt.body)
		if status != http.StatusUnauthorized || ts.ErrorCode(body) != "unauthorized" {
			t.Errorf("%s %s with the old token = %d %v, want 401 unauthorized", tt.method, tt.path, status, body)
		}
	}

	// Everything the account owned is gone from the fakes' live rows.
	if n := len(repos.BankAccounts.Deleted(func(entity.BankAccount) bool { return true })); n != 1 {
		t.Errorf("deleted bank accounts = %d, want 1", n)
	}
	if n := len(repos.Expenses.Deleted(func(repository.ExpenseWithInstallments) bool { return true })); n != 1 {
		t.Errorf("deleted expenses = %d, want 1", n)
	}
	if n := len(repos.Tags.Deleted(func(entity.Tag) bool { return true })); n != 1 {
		t.Errorf("deleted tags = %d, want 1", n)
	}

	// The same email can register again, into an empty account.
	fresh := ts.RegisterAndLogin(t, srv)
	for _, path := range []string{"/api/v1/expenses", "/api/v1/bank-accounts", "/api/v1/tags"} {
		if status, items := ts.CallList(t, srv, http.MethodGet, path, fresh, ""); status != http.StatusOK || len(items) != 0 {
			t.Errorf("GET %s on the new account = %d with %d items, want 200 and none", path, status, len(items))
		}
	}
}
