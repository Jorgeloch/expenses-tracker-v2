package shared_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// stubLimiter blocks every key for wait (when blocked) and records the calls.
type stubLimiter struct {
	wait     time.Duration
	blocked  bool
	taken    []string
	released []string
}

func (l *stubLimiter) Take(key string) (time.Duration, bool) {
	l.taken = append(l.taken, key)
	return l.wait, !l.blocked
}

func (l *stubLimiter) Release(key string) { l.released = append(l.released, key) }

// limitedEngine mounts POST /x behind RateLimitByIP and answers the status the handler is
// told through the "status" query parameter. It trusts no proxy.
func limitedEngine(t *testing.T, limiter *stubLimiter, ran *int) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	r.POST("/x", shared.RateLimitByIP(limiter, "login"), func(c *gin.Context) {
		*ran++
		if c.Query("status") == "401" {
			c.Status(http.StatusUnauthorized)
			return
		}
		c.Status(http.StatusNoContent)
	})
	return r
}

func post(r http.Handler, path, remoteAddr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRateLimitByIPCountsEveryAttemptUnderScopeAndIP(t *testing.T) {
	limiter, ran := &stubLimiter{}, 0
	r := limitedEngine(t, limiter, &ran)

	post(r, "/x", "203.0.113.9:5555")
	post(r, "/x?status=401", "203.0.113.9:6000") // a failed attempt counts too
	post(r, "/x", "[2001:db8::1]:80")

	wantKeys := []string{"login:203.0.113.9", "login:203.0.113.9", "login:2001:db8::1"}
	if got := limiter.taken; len(got) != 3 || got[0] != wantKeys[0] || got[1] != wantKeys[1] || got[2] != wantKeys[2] {
		t.Errorf("taken = %v, want %v", got, wantKeys)
	}
	if len(limiter.released) != 0 {
		t.Errorf("the middleware must never give an attempt back, released %v", limiter.released)
	}
	if ran != 3 {
		t.Errorf("the handler ran %d times, want 3", ran)
	}
}

func TestRateLimitByIPBlocksWith429AndRetryAfter(t *testing.T) {
	limiter, ran := &stubLimiter{blocked: true, wait: 90*time.Second + 200*time.Millisecond}, 0
	r := limitedEngine(t, limiter, &ran)

	rec := post(r, "/x", "203.0.113.9:5555")

	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "91" {
		t.Fatalf("got %d Retry-After %q, want 429 and 91 (rounded up)", rec.Code, rec.Header().Get("Retry-After"))
	}
	body := rec.Body.Bytes()
	var env ts.Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("invalid JSON %s", body)
	}
	ts.CheckEnvelope(t, rec.Code, env, body)
	if string(env.Data) != `{"code":"too_many_requests"}` {
		t.Errorf("data = %s", env.Data)
	}
	if ran != 0 || len(limiter.released) != 0 {
		t.Errorf("a blocked request must not reach the handler (%d) nor give anything back (%v)", ran, limiter.released)
	}
}

func TestRateLimitByIPWithoutLimiterLetsEverythingThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ran := 0
	r.POST("/x", shared.RateLimitByIP(nil, "login"), func(c *gin.Context) { ran++; c.Status(http.StatusNoContent) })

	for range 5 {
		if rec := post(r, "/x", "203.0.113.9:5555"); rec.Code != http.StatusNoContent {
			t.Fatalf("got %d with no limiter", rec.Code)
		}
	}
	if ran != 5 {
		t.Errorf("ran %d times", ran)
	}
}
