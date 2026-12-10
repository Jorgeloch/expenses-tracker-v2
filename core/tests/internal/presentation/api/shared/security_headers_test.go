package shared_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// apiOnly are the headers that only the JSON API gets (not the Swagger UI, which needs scripts).
var apiOnly = map[string]string{
	"Cache-Control":           "no-store",
	"X-Frame-Options":         "DENY",
	"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
}

var everywhere = map[string]string{
	"X-Content-Type-Options": "nosniff",
	"Referrer-Policy":        "no-referrer",
}

func TestSecurityHeaders(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{Docs: true})
	token := ts.RegisterAndLogin(t, srv)

	tests := []struct {
		name, method, path, token string
		api                       bool
	}{
		{"api success", http.MethodGet, "/api/v1/me", token, true},
		{"api error", http.MethodGet, "/api/v1/me", "", true},
		{"api unknown route", http.MethodGet, "/api/v1/nothing", "", true},
		{"api 204", http.MethodPost, "/api/v1/auth/logout", "", true},
		{"health check", http.MethodGet, "/healthz", "", false},
		{"swagger json", http.MethodGet, "/swagger/v1/doc.json", "", false},
		{"swagger ui", http.MethodGet, "/swagger/v1/index.html", "", false},
		{"unknown route", http.MethodGet, "/nothing", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := ""
			if tt.method == http.MethodPost {
				body = `{"refreshToken":"x"}`
			}
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if body != "" {
				req = httptest.NewRequest(tt.method, tt.path, stringsReader(body))
				req.Header.Set("Content-Type", "application/json")
			}
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			for name, want := range everywhere {
				if got := rec.Header().Get(name); got != want {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
			}
			for name, want := range apiOnly {
				got := rec.Header().Get(name)
				if tt.api && got != want {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
				if !tt.api && got != "" {
					t.Errorf("%s = %q, must not be set outside the API", name, got)
				}
			}
		})
	}
}
