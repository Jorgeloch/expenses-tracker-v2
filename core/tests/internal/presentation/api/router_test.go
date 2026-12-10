package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/ratelimit"
	v1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// The health check is for load balancers, outside the API: it isn't wrapped in the envelope.
func TestHealth(t *testing.T) {
	ok := ts.NewServer(t, ts.ServerOptions{Health: func(context.Context) error { return nil }})
	if status, body := ts.Send(t, ok, http.MethodGet, "/healthz", "", ""); status != http.StatusOK || string(body) != `{"status":"ok"}` {
		t.Errorf("healthy = %d %s", status, body)
	}
	down := ts.NewServer(t, ts.ServerOptions{Health: func(context.Context) error { return errors.New("db down") }})
	if status, _ := ts.Send(t, down, http.MethodGet, "/healthz", "", ""); status != http.StatusServiceUnavailable {
		t.Errorf("unhealthy = %d", status)
	}
}

func TestUnknownRoutesUseTheErrorEnvelope(t *testing.T) {
	srv := ts.NewServer(t, ts.ServerOptions{})
	for path, want := range map[string]struct {
		method string
		status int
		code   string
	}{
		"/api/v1/nothing-here": {http.MethodGet, http.StatusNotFound, "not_found"},
		"/api/v1/auth/login":   {http.MethodGet, http.StatusMethodNotAllowed, "method_not_allowed"},
	} {
		status, body := ts.Call(t, srv, want.method, path, "", "")
		if status != want.status || ts.ErrorCode(body) != want.code {
			t.Errorf("%s %s = %d %v, want %d %s", want.method, path, status, body, want.status, want.code)
		}
	}
}

func TestSwaggerUIServed(t *testing.T) {
	get := func(opts ts.ServerOptions, path string) int {
		rec := httptest.NewRecorder()
		ts.NewServer(t, opts).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec.Code
	}
	for _, path := range []string{"/swagger/v1/doc.json", "/swagger/v1/index.html"} {
		if status := get(ts.ServerOptions{Docs: true}, path); status != http.StatusOK {
			t.Errorf("GET %s = %d", path, status)
		}
	}
	if status := get(ts.ServerOptions{}, "/swagger/v1/doc.json"); status != http.StatusNotFound {
		t.Errorf("docs should be off unless ServeDocs is set, got %d", status)
	}
}

// authCall sends a JSON POST as a client at remoteAddr, with an optional X-Forwarded-For.
func authCall(srv http.Handler, path, body, remoteAddr, forwardedFor string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

const (
	goodLogin = `{"email":"jorge@example.com","password":"s3cret-pass"}`
	badLogin  = `{"email":"jorge@example.com","password":"wrong-pass"}`
	peer      = "192.0.2.1:4321"
)

func window(limit int) *ratelimit.FixedWindow {
	return &ratelimit.FixedWindow{Limit: limit, Window: time.Minute}
}

// limitedServer registers jorge@example.com on a server without limits first, then returns
// a server over the same data with the given limits.
func limitedServer(t *testing.T, limits v1.Limiters, proxies ...string) http.Handler {
	t.Helper()
	repos := ts.NewRepositories()
	open := ts.NewServer(t, ts.ServerOptions{Repos: repos})
	if rec := authCall(open, "register", `{"name":"Jorge","email":"jorge@example.com","password":"s3cret-pass"}`, peer, ""); rec.Code != http.StatusCreated {
		t.Fatalf("register = %d", rec.Code)
	}
	return ts.NewServer(t, ts.ServerOptions{Repos: repos, Limiters: limits, TrustedProxies: proxies})
}

func assertTooManyRequests(t *testing.T, rec *httptest.ResponseRecorder, what string) {
	t.Helper()
	var env ts.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s: invalid JSON %s", what, rec.Body)
	}
	seconds, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if rec.Code != http.StatusTooManyRequests || string(env.Data) != `{"code":"too_many_requests"}` || err != nil || seconds < 1 || seconds > 60 {
		t.Errorf("%s = %d %s Retry-After %q, want 429 too_many_requests with 1..60 seconds", what, rec.Code, rec.Body, rec.Header().Get("Retry-After"))
	}
	ts.CheckEnvelope(t, rec.Code, env, rec.Body.Bytes())
}

func TestLoginIsLimitedPerIP(t *testing.T) {
	srv := limitedServer(t, v1.Limiters{LoginIP: window(2)})
	for i := range 2 {
		if rec := authCall(srv, "login", badLogin, peer, ""); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d, want 401", i+1, rec.Code)
		}
	}
	assertTooManyRequests(t, authCall(srv, "login", goodLogin, peer, ""), "the third attempt, with the right password")
	if rec := authCall(srv, "login", goodLogin, "198.51.100.7:1111", ""); rec.Code != http.StatusOK {
		t.Errorf("another IP = %d, want 200", rec.Code)
	}
}

func TestLoginIsLimitedPerEmailOnFailuresOnly(t *testing.T) {
	srv := limitedServer(t, v1.Limiters{LoginEmail: window(2)})
	for range 5 { // successes don't count, from any address
		if rec := authCall(srv, "login", goodLogin, peer, ""); rec.Code != http.StatusOK {
			t.Fatalf("successful login = %d", rec.Code)
		}
	}
	for i := range 2 {
		if rec := authCall(srv, "login", badLogin, "198.51.100."+strconv.Itoa(i+1)+":1", ""); rec.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d = %d", i+1, rec.Code)
		}
	}
	// The email is blocked for everyone, even with the right password, from a new address.
	assertTooManyRequests(t, authCall(srv, "login", goodLogin, "203.0.113.50:1", ""), "the email after two failures")
	assertTooManyRequests(t, authCall(srv, "login", strings.ToUpper(goodLogin), "203.0.113.51:1", ""), "the same email in another case")
	// Unknown emails answer the same once blocked (no account oracle) and others are free.
	unknown := `{"email":"ghost@example.com","password":"x-x-x-x-x"}`
	for range 2 {
		authCall(srv, "login", unknown, peer, "")
	}
	assertTooManyRequests(t, authCall(srv, "login", unknown, peer, ""), "an unknown email after two failures")
}

func TestRegisterAndRefreshAreLimitedPerIPAndLogoutIsNot(t *testing.T) {
	srv := limitedServer(t, v1.Limiters{RegisterIP: window(2), RefreshIP: window(2)})
	for i := range 2 {
		body := `{"name":"N","email":"n` + strconv.Itoa(i) + `@example.com","password":"s3cret-pass"}`
		if rec := authCall(srv, "register", body, peer, ""); rec.Code != http.StatusCreated {
			t.Fatalf("register %d = %d", i+1, rec.Code)
		}
	}
	assertTooManyRequests(t, authCall(srv, "register", `{"name":"N","email":"n9@example.com","password":"s3cret-pass"}`, peer, ""), "the third registration")

	for range 2 {
		if rec := authCall(srv, "refresh", `{"refreshToken":"nope"}`, peer, ""); rec.Code != http.StatusUnauthorized {
			t.Fatalf("refresh = %d, want 401", rec.Code)
		}
	}
	assertTooManyRequests(t, authCall(srv, "refresh", `{"refreshToken":"nope"}`, peer, ""), "the third refresh")

	for range 10 {
		if rec := authCall(srv, "logout", `{"refreshToken":"nope"}`, peer, ""); rec.Code != http.StatusNoContent {
			t.Fatalf("logout = %d, want 204 (never limited)", rec.Code)
		}
	}
}

func TestForwardedForIsIgnoredFromAnUntrustedPeer(t *testing.T) {
	srv := limitedServer(t, v1.Limiters{LoginIP: window(1)}) // no trusted proxies
	if rec := authCall(srv, "login", badLogin, peer, "1.1.1.1"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("first = %d", rec.Code)
	}
	// A client picking a fresh X-Forwarded-For still lands in the bucket of its real address.
	assertTooManyRequests(t, authCall(srv, "login", badLogin, peer, "2.2.2.2"), "a forged X-Forwarded-For")
}

func TestForwardedForIsHonouredFromATrustedPeer(t *testing.T) {
	srv := limitedServer(t, v1.Limiters{LoginIP: window(1)}, "192.0.2.1")
	if rec := authCall(srv, "login", badLogin, peer, "1.1.1.1"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("client 1 = %d", rec.Code)
	}
	if rec := authCall(srv, "login", badLogin, peer, "2.2.2.2"); rec.Code != http.StatusUnauthorized {
		t.Errorf("client 2 behind the proxy = %d, want its own bucket", rec.Code)
	}
	// What the client wrote to the left is ignored: the proxy's entry (the right-most) counts.
	assertTooManyRequests(t, authCall(srv, "login", badLogin, peer, "9.9.9.9, 1.1.1.1"), "client 1 with a spoofed left entry")
}
