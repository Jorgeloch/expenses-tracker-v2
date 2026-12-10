package shared_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func sendAs(srv http.Handler, method, path, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func TestNonJSONBodiesAre415(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	for name, contentType := range map[string]string{
		"text/plain (a cross-site simple request)": "text/plain",
		"form":            "application/x-www-form-urlencoded",
		"no content type": "",
		"multipart":       "multipart/form-data; boundary=x",
	} {
		rec := sendAs(srv, http.MethodPost, "/api/v1/auth/login", contentType, `{"email":"a@b.com","password":"x"}`)
		if rec.Code != http.StatusUnsupportedMediaType || !strings.Contains(rec.Body.String(), `"unsupported_media_type"`) {
			t.Errorf("%s: got %d %s, want 415 unsupported_media_type", name, rec.Code, rec.Body)
		}
	}
}

func TestJSONContentTypesAreAccepted(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	for _, contentType := range []string{"application/json", "application/json; charset=utf-8", "Application/JSON;charset=UTF-8"} {
		rec := sendAs(srv, http.MethodPost, "/api/v1/auth/login", contentType, `{"email":"a@b.com","password":"xxxxxxxx"}`)
		if rec.Code != http.StatusUnauthorized { // wrong credentials: it got as far as the use case
			t.Errorf("%q: got %d %s, want the request to reach the use case (401)", contentType, rec.Code, rec.Body)
		}
	}
}

func TestRequestsWithoutABodyNeedNoContentType(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /me without a body = %d", rec.Code)
	}
	del := httptest.NewRequest(http.MethodDelete, "/api/v1/tags/"+"0190a000-0000-7000-8000-000000000001", nil)
	del.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, del)
	if rec.Code == http.StatusUnsupportedMediaType {
		t.Errorf("DELETE without a body = 415")
	}
}

func TestAuthenticatedRoutesAlsoNeedJSON(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/me", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("PATCH /me as text/plain = %d, want 415", rec.Code)
	}
}
