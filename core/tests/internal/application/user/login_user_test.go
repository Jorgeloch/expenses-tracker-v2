package user_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/ratelimit"
	"github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestLoginUser(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")

	out, err := f.login.Execute(context.Background(), dto.LoginUserRequestDTO{Email: " JORGE@example.com", Password: "s3cret-pass"})
	if err != nil || out.User.ID != reg.User.ID || out.Token == "" {
		t.Fatalf("login = %+v, %v", out, err)
	}
}

func TestLoginUserInvalidCredentials(t *testing.T) {
	f := newFixture()
	f.mustRegister(t, "jorge@example.com")

	for _, in := range []dto.LoginUserRequestDTO{
		{Email: "jorge@example.com", Password: "wrong-pass"},
		{Email: "nobody@example.com", Password: "s3cret-pass"},
	} {
		if _, err := f.login.Execute(context.Background(), in); !errors.Is(err, user.ErrInvalidCredentials) {
			t.Errorf("login(%s) = %v, want ErrInvalidCredentials", in.Email, err)
		}
	}
}

func TestLoginUserIssuesARefreshToken(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	f.clock.now = f.clock.now.Add(time.Hour)

	out, err := f.login.Execute(context.Background(), dto.LoginUserRequestDTO{Email: "jorge@example.com", Password: "s3cret-pass"})
	if err != nil {
		t.Fatal(err)
	}
	if out.RefreshToken == "" || out.RefreshToken == reg.RefreshToken {
		t.Errorf("login must issue its own refresh token, got %q", out.RefreshToken)
	}
	if !out.ExpiresAt.Equal(f.clock.now.Add(accessTTL)) || !out.RefreshExpiresAt.Equal(f.clock.now.Add(idleTTL)) {
		t.Errorf("expiries = %v, %v", out.ExpiresAt, out.RefreshExpiresAt)
	}
	stored := f.tokens.OfUser(idOf(t, out.User))
	if len(stored) != 2 || stored[1].TokenHash == out.RefreshToken || stored[1].TokenHash != "hash:"+out.RefreshToken {
		t.Errorf("stored tokens = %+v; the row must keep the hash, never the plain token", stored)
	}
	if stored[0].FamilyID == stored[1].FamilyID {
		t.Error("every login starts its own family")
	}
}

// fakeLimiter is an application.AttemptLimiter that blocks the keys in blocked and records
// what it is asked.
type fakeLimiter struct {
	blocked  map[string]time.Duration
	taken    []string
	released []string
}

func (l *fakeLimiter) Take(key string) (time.Duration, bool) {
	l.taken = append(l.taken, key)
	retry, blocked := l.blocked[key]
	return retry, !blocked
}

func (l *fakeLimiter) Release(key string) { l.released = append(l.released, key) }

// countingHasher counts the password checks, the expensive part of a login.
type countingHasher struct {
	testsupport.PlainHasher
	matches int
}

func (h *countingHasher) Matches(hash, password string) bool {
	h.matches++
	return h.PlainHasher.Matches(hash, password)
}

func TestLoginUserBlockedEmailIsRejectedWithoutHashing(t *testing.T) {
	f := newFixture()
	f.mustRegister(t, "jorge@example.com")
	hasher := &countingHasher{}
	limiter := &fakeLimiter{blocked: map[string]time.Duration{"login-email:jorge@example.com": 7 * time.Minute}}
	login := f.login
	login.Hasher, login.EmailAttempts = hasher, limiter

	// Right password or wrong, known email or not: the limit speaks first.
	for _, email := range []string{" JORGE@example.com", "jorge@example.com"} {
		_, err := login.Execute(context.Background(), dto.LoginUserRequestDTO{Email: email, Password: "s3cret-pass"})
		var limited *domainerr.TooManyRequestsError
		if !errors.Is(err, domainerr.ErrTooManyRequests) || !errors.As(err, &limited) || limited.RetryAfter != 7*time.Minute {
			t.Errorf("login(%q) = %v, want too many requests with 7m", email, err)
		}
	}
	if hasher.matches != 0 || len(limiter.released) != 0 {
		t.Errorf("a blocked login must not hash (%d) nor give an attempt back (%v)", hasher.matches, limiter.released)
	}
}

func TestLoginUserOnlyFailuresStayCounted(t *testing.T) {
	f := newFixture()
	f.mustRegister(t, "jorge@example.com")
	limiter := &fakeLimiter{}
	login := f.login
	login.EmailAttempts = limiter
	ctx := context.Background()

	_, _ = login.Execute(ctx, dto.LoginUserRequestDTO{Email: "Jorge@Example.com", Password: "wrong-pass"})
	_, _ = login.Execute(ctx, dto.LoginUserRequestDTO{Email: "nobody@example.com", Password: "s3cret-pass"})
	if want := []string{"login-email:jorge@example.com", "login-email:nobody@example.com"}; !slices.Equal(limiter.taken, want) {
		t.Errorf("taken %v, want %v (unknown emails count too: no account oracle)", limiter.taken, want)
	}
	if len(limiter.released) != 0 {
		t.Errorf("failures must stay counted, released %v", limiter.released)
	}

	if _, err := login.Execute(ctx, dto.LoginUserRequestDTO{Email: "jorge@example.com", Password: "s3cret-pass"}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"login-email:jorge@example.com"}; !slices.Equal(limiter.released, want) {
		t.Errorf("a successful login must give its attempt back, released %v", limiter.released)
	}
}

// Takes happen before any hashing, so a burst for one email can't slip past the limit: of N
// concurrent wrong-password logins exactly Limit are checked (and fail), the rest are 429.
func TestLoginUserConcurrentBurstIsLimitedExactly(t *testing.T) {
	f := newFixture()
	f.mustRegister(t, "jorge@example.com")
	login := f.login
	login.EmailAttempts = &ratelimit.FixedWindow{Limit: 5, Window: time.Hour}

	const burst = 100
	var invalid, limited, other atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range burst {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := login.Execute(context.Background(), dto.LoginUserRequestDTO{Email: "jorge@example.com", Password: "wrong-pass"})
			switch {
			case errors.Is(err, user.ErrInvalidCredentials):
				invalid.Add(1)
			case errors.Is(err, domainerr.ErrTooManyRequests):
				limited.Add(1)
			default:
				other.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if invalid.Load() != 5 || limited.Load() != burst-5 || other.Load() != 0 {
		t.Errorf("%d invalid-credentials, %d limited, %d other; want 5, %d, 0", invalid.Load(), limited.Load(), other.Load(), burst-5)
	}
}
