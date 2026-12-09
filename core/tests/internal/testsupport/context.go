package testsupport

import (
	"context"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// UserContext returns a context acting as a brand-new user, and that user's ID.
func UserContext(t *testing.T) (context.Context, valueobject.ID) {
	t.Helper()
	id, err := valueobject.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	return actor.WithUser(context.Background(), id), id
}

// FixedClock returns a clock stuck at the given date.
func FixedClock(year int, month time.Month, day int) func() time.Time {
	return func() time.Time { return time.Date(year, month, day, 12, 0, 0, 0, time.UTC) }
}

// Ptr returns a pointer to v, for optional DTO fields.
func Ptr[T any](v T) *T { return &v }

// MustID parses an ID returned in a DTO.
func MustID(t *testing.T, s string) valueobject.ID {
	t.Helper()
	id, err := valueobject.FromString(s)
	if err != nil {
		t.Fatalf("invalid ID %q: %v", s, err)
	}
	return id
}

// MustDate parses a YYYY-MM-DD date or fails the test.
func MustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := valueobject.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// MustMoney parses a decimal amount ("50.10") or fails the test.
func MustMoney(t *testing.T, s string) valueobject.Money {
	t.Helper()
	m, err := valueobject.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
