package application

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Clock returns the current time. A nil Clock uses time.Now, so use cases only set it in
// tests.
type Clock func() time.Time

// Today returns the current date (midnight UTC).
func (c Clock) Today() time.Time {
	if c == nil {
		return valueobject.DateOf(time.Now())
	}
	return valueobject.DateOf(c())
}

// Now returns the current instant in UTC.
func (c Clock) Now() time.Time {
	if c == nil {
		return time.Now().UTC()
	}
	return c().UTC()
}
