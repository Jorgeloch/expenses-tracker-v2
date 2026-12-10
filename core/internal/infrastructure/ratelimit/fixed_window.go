// Package ratelimit implements application.AttemptLimiter in memory (ADR 0034).
package ratelimit

import (
	"sort"
	"sync"
	"time"
)

// DefaultMaxKeys bounds the memory of a FixedWindow when MaxKeys isn't set.
const DefaultMaxKeys = 100_000

// FixedWindow allows Limit attempts per key in each window of length Window. A key's window
// starts at its first attempt and ends Window later; then the count starts over. Counters
// live in this process only and reset on restart.
//
// The zero value of the optional fields works (time.Now, DefaultMaxKeys). Use it through a
// pointer.
type FixedWindow struct {
	Limit  int
	Window time.Duration
	// Now returns the current time; nil uses time.Now. Tests set it.
	Now func() time.Time
	// MaxKeys bounds the number of keys kept, so an attacker cycling through emails can't grow
	// the map without limit. When a new key arrives at the bound, expired windows are swept
	// and, if the map is still full, the oldest tenth of the windows is dropped at once, so
	// the cost of the eviction is spread over many inserts.
	MaxKeys int

	mu      sync.Mutex
	windows map[string]window
}

type window struct {
	start time.Time
	count int
}

// Take implements application.AttemptLimiter.
func (f *FixedWindow) Take(key string) (time.Duration, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.now()
	if f.windows == nil {
		f.windows = map[string]window{}
	}
	w, ok := f.windows[key]
	switch {
	case ok && now.Before(w.start.Add(f.Window)):
		if w.count >= f.Limit {
			return w.start.Add(f.Window).Sub(now), false
		}
		w.count++
	default:
		if !ok {
			f.makeRoom(now)
		}
		w = window{start: now, count: 1}
	}
	f.windows[key] = w
	return 0, true
}

// Release implements application.AttemptLimiter.
func (f *FixedWindow) Release(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w, ok := f.windows[key]
	if !ok || !f.now().Before(w.start.Add(f.Window)) {
		return
	}
	if w.count--; w.count <= 0 {
		delete(f.windows, key)
		return
	}
	f.windows[key] = w
}

// Len returns how many keys are being tracked.
func (f *FixedWindow) Len() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.windows)
}

// makeRoom leaves space for one more key. At the bound it drops the expired windows and, if
// that isn't enough, the oldest tenth of the bound in one go (amortized cheap: the sort runs
// once per MaxKeys/10 new keys).
func (f *FixedWindow) makeRoom(now time.Time) {
	maxKeys := f.MaxKeys
	if maxKeys <= 0 {
		maxKeys = DefaultMaxKeys
	}
	if len(f.windows) < maxKeys {
		return
	}
	for key, w := range f.windows {
		if !now.Before(w.start.Add(f.Window)) {
			delete(f.windows, key)
		}
	}
	if len(f.windows) < maxKeys {
		return
	}
	keys := make([]string, 0, len(f.windows))
	for key := range f.windows {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return f.windows[keys[i]].start.Before(f.windows[keys[j]].start) })
	drop := max(maxKeys/10, 1)
	for _, key := range keys[:drop] {
		delete(f.windows, key)
	}
}

func (f *FixedWindow) now() time.Time {
	if f.Now != nil {
		return f.Now()
	}
	return time.Now()
}
