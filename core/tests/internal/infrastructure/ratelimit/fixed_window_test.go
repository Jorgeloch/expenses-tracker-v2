package ratelimit_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/ratelimit"
)

var t0 = time.Date(2026, time.December, 9, 12, 0, 0, 0, time.UTC)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newLimiter(limit int, window time.Duration, maxKeys int) (*ratelimit.FixedWindow, *fakeClock) {
	clock := &fakeClock{now: t0}
	return &ratelimit.FixedWindow{Limit: limit, Window: window, Now: clock.Now, MaxKeys: maxKeys}, clock
}

var _ application.AttemptLimiter = (*ratelimit.FixedWindow)(nil)

func TestFixedWindowAllowsLimitAttemptsThenBlocksUntilTheWindowEnds(t *testing.T) {
	l, clock := newLimiter(3, 15*time.Minute, 0)

	for i := range 3 {
		if _, ok := l.Take("ip"); !ok {
			t.Fatalf("attempt %d blocked before the limit", i+1)
		}
	}
	clock.Advance(5 * time.Minute)
	retry, ok := l.Take("ip")
	if ok || retry != 10*time.Minute {
		t.Errorf("Take = %v, %v; want blocked for the 10m left of the window", retry, ok)
	}
}

func TestFixedWindowResetsWhenTheWindowEnds(t *testing.T) {
	l, clock := newLimiter(1, time.Minute, 0)
	l.Take("ip")
	if _, ok := l.Take("ip"); ok {
		t.Fatal("must be blocked after the only attempt")
	}

	clock.Advance(time.Minute - time.Nanosecond)
	if retry, ok := l.Take("ip"); ok || retry != time.Nanosecond {
		t.Errorf("just before the end: %v, %v", retry, ok)
	}
	clock.Advance(time.Nanosecond) // the window is over exactly at start + Window
	if _, ok := l.Take("ip"); !ok {
		t.Error("a new window must let the key in")
	}
	if retry, ok := l.Take("ip"); ok || retry != time.Minute {
		t.Errorf("the new window starts at its first attempt: %v, %v", retry, ok)
	}
}

func TestFixedWindowBlockedTakesAreNotCounted(t *testing.T) {
	l, _ := newLimiter(1, time.Minute, 0)
	l.Take("ip")
	for range 10 {
		l.Take("ip") // blocked
	}
	l.Release("ip") // gives back the one that counted
	if _, ok := l.Take("ip"); !ok {
		t.Error("blocked takes must not have been counted: one Release must free the key")
	}
}

func TestFixedWindowReleaseGivesOneAttemptBack(t *testing.T) {
	l, _ := newLimiter(2, time.Minute, 0)
	l.Take("ip")
	l.Take("ip")
	if _, ok := l.Take("ip"); ok {
		t.Fatal("the third must be blocked")
	}
	l.Release("ip")
	if _, ok := l.Take("ip"); !ok {
		t.Error("after a Release one attempt is available again")
	}
	if _, ok := l.Take("ip"); ok {
		t.Error("and only one")
	}
}

func TestFixedWindowReleaseIsHarmless(t *testing.T) {
	l, clock := newLimiter(1, time.Minute, 0)
	l.Release("never-seen") // unknown key
	if l.Len() != 0 {
		t.Errorf("Release created %d entries", l.Len())
	}
	l.Take("ip")
	l.Release("ip")
	l.Release("ip") // more releases than takes
	if l.Len() != 0 {
		t.Errorf("an emptied window must be dropped, Len = %d", l.Len())
	}
	if _, ok := l.Take("ip"); !ok {
		t.Error("the key must be free")
	}
	if _, ok := l.Take("ip"); ok {
		t.Error("extra releases must not create credit")
	}
	clock.Advance(2 * time.Minute)
	l.Release("ip") // expired window: nothing to give back to the new one
	l.Take("ip")
	if _, ok := l.Take("ip"); ok {
		t.Error("a Release of an expired window must not refund the next one")
	}
}

func TestFixedWindowKeysAreIndependent(t *testing.T) {
	l, _ := newLimiter(1, time.Minute, 0)
	l.Take("a")
	if _, ok := l.Take("a"); ok {
		t.Error("a must be blocked")
	}
	if _, ok := l.Take("b"); !ok {
		t.Error("b must be untouched by a")
	}
}

func TestFixedWindowSweepsExpiredKeysFirstWhenFull(t *testing.T) {
	l, clock := newLimiter(1, time.Minute, 3)
	for _, k := range []string{"a", "b", "c"} {
		l.Take(k)
	}
	clock.Advance(2 * time.Minute) // all three expired
	l.Take("d")
	if l.Len() != 1 {
		t.Errorf("Len = %d, want the 3 expired keys swept and only d left", l.Len())
	}
}

// Exactly Limit of N goroutines racing for one key get in: Take is atomic, unlike a Check
// followed by a Record.
func TestFixedWindowTakeAdmitsExactlyLimitUnderConcurrency(t *testing.T) {
	const limit, goroutines = 5, 200
	l, _ := newLimiter(limit, time.Hour, 0)
	var admitted atomic.Int64
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	ready.Add(goroutines)
	done.Add(goroutines)
	for range goroutines {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			if _, ok := l.Take("one-key"); ok {
				admitted.Add(1)
			}
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	if got := admitted.Load(); got != limit {
		t.Errorf("%d of %d goroutines got in, want exactly %d", got, goroutines, limit)
	}
}

func TestFixedWindowEvictsInBatchesAndKeepsTheNewest(t *testing.T) {
	const maxKeys = 1000
	l, clock := newLimiter(1, time.Hour, maxKeys)
	for i := range maxKeys {
		l.Take(fmt.Sprintf("old-%04d", i))
		clock.Advance(time.Second)
	}
	if l.Len() != maxKeys {
		t.Fatalf("Len = %d before overflowing", l.Len())
	}

	// The first key past the bound evicts a batch (the oldest ~10%), not just one key...
	l.Take("new-0")
	afterBatch := l.Len()
	if afterBatch > maxKeys-maxKeys/20 || afterBatch < maxKeys-maxKeys/5 {
		t.Fatalf("Len = %d after the overflow, want a batch of roughly 10%% evicted", afterBatch)
	}
	// ...so the following inserts have room and evict nothing.
	for i := 1; i <= 50; i++ {
		l.Take(fmt.Sprintf("new-%d", i))
	}
	if l.Len() != afterBatch+50 {
		t.Errorf("Len = %d, want %d: inserts after a batch must not evict again", l.Len(), afterBatch+50)
	}

	// Correctness: the oldest are gone, the newest are still limited.
	if _, ok := l.Take("old-0000"); !ok {
		t.Error("the oldest key should have been evicted")
	}
	if _, ok := l.Take(fmt.Sprintf("old-%04d", maxKeys-1)); ok {
		t.Error("the newest old key must still be limited")
	}
	if _, ok := l.Take("new-0"); ok {
		t.Error("new keys must be limited")
	}
	// Under sustained pressure the map never exceeds the bound.
	for i := range 5 * maxKeys {
		l.Take(fmt.Sprintf("flood-%d", i))
		if l.Len() > maxKeys {
			t.Fatalf("Len = %d exceeds MaxKeys", l.Len())
		}
	}
}

func TestFixedWindowIsSafeForConcurrentUse(t *testing.T) {
	l, clock := newLimiter(5, time.Minute, 50)
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				key := fmt.Sprintf("k%d", (g*7+i)%80)
				if _, ok := l.Take(key); ok && i%3 == 0 {
					l.Release(key)
				}
				if i%50 == 0 {
					clock.Advance(time.Second)
				}
			}
		}()
	}
	wg.Wait()
	if l.Len() > 50 {
		t.Errorf("Len = %d, want at most MaxKeys", l.Len())
	}
}
