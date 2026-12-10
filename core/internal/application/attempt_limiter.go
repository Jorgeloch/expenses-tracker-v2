package application

import "time"

// AttemptLimiter counts attempts per key and says when a key has used them all (ADR 0034).
//
// Checking and counting are one atomic step (Take), so concurrent requests can't all pass a
// check before any of them is counted. A caller that wants only failures to count Takes
// first and Releases the attempt when it turns out to be a success.
type AttemptLimiter interface {
	// Take counts one attempt of key when the key is within its limit and reports true.
	// When the limit is used up it counts nothing and returns how long until the key can
	// try again.
	Take(key string) (retryAfter time.Duration, allowed bool)
	// Release gives back one attempt that was Taken in the current window. It is a no-op for
	// an unknown key or an expired window.
	Release(key string)
}
