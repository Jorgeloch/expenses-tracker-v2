package shared_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func stringsReader(s string) io.Reader { return strings.NewReader(s) }

// oversizedJSON is a valid JSON object a little over 1 MiB.
func oversizedJSON() string {
	return `{"name":"` + strings.Repeat("a", 1<<20+1) + `"}`
}

func TestBodiesOverOneMiBAre413(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)

	for name, call := range map[string]struct{ method, path, token string }{
		"public route":        {http.MethodPost, "/api/v1/auth/login", ""},
		"authenticated route": {http.MethodPatch, "/api/v1/me", token},
	} {
		// Known length: refused from the Content-Length, before any reading.
		status, body := ts.Call(t, srv, call.method, call.path, call.token, oversizedJSON())
		if status != http.StatusRequestEntityTooLarge || ts.ErrorCode(body) != "payload_too_large" {
			t.Errorf("%s: got %d %q, want 413 payload_too_large", name, status, ts.ErrorCode(body))
		}

		// Unknown length (chunked): stopped while reading.
		req := httptest.NewRequest(call.method, call.path, strings.NewReader(oversizedJSON()))
		req.ContentLength = -1
		req.Header.Set("Content-Type", "application/json")
		if call.token != "" {
			req.Header.Set("Authorization", "Bearer "+call.token)
		}
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), `"payload_too_large"`) {
			t.Errorf("%s, chunked: got %d, want 413 payload_too_large", name, rec.Code)
		}
	}
}

func TestBodiesUpToOneMiBAreAccepted(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	// Just under the cap: the body is read and then judged on its content (422 for a name
	// that is too long is fine; 413 is not).
	body := `{"name":"` + strings.Repeat("a", 1<<20-64) + `"}`
	if status, data := ts.Call(t, srv, http.MethodPatch, "/api/v1/me", token, body); status == http.StatusRequestEntityTooLarge {
		t.Errorf("a body under the cap got %d %q", status, ts.ErrorCode(data))
	}
}

func TestBodylessRequestsAreUnaffectedByTheCap(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	if status, _ := ts.Call(t, srv, http.MethodGet, "/api/v1/me", token, ""); status != http.StatusOK {
		t.Errorf("GET /me = %d", status)
	}
}

// The invoice upload keeps its own limit (IMPORT_MAX_BYTES) instead of the 1 MiB one.
func TestUploadIsNotCappedAtOneMiB(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	token := ts.RegisterAndLogin(t, srv)
	account := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)

	var body bytes.Buffer
	body.WriteString("--b\r\nContent-Disposition: form-data; name=\"file\"; filename=\"f.pdf\"\r\nContent-Type: application/pdf\r\n\r\n")
	body.WriteString(ts.FakePDF)
	body.WriteString(strings.Repeat("0", 2<<20))
	body.WriteString("\r\n--b--\r\n")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/bank-accounts/"+account["id"].(string)+"/invoices", &body)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=b")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Errorf("a 2 MiB PDF = %d %s, want 202", rec.Code, rec.Body)
	}
}
