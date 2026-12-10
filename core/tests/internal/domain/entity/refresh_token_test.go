package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

var tokenNow = time.Date(2026, time.December, 9, 12, 0, 0, 0, time.UTC)

func newRefreshToken(t *testing.T, idle time.Duration, familyExpires time.Time) entity.RefreshToken {
	t.Helper()
	tok, err := entity.NewRefreshToken(newID(t), newID(t), "hash", tokenNow, idle, familyExpires)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestNewRefreshTokenExpiryIsTheEarlierOfIdleAndFamily(t *testing.T) {
	tests := map[string]struct {
		idle          time.Duration
		familyExpires time.Time
		want          time.Time
	}{
		"idle first":   {24 * time.Hour, tokenNow.Add(7 * 24 * time.Hour), tokenNow.Add(24 * time.Hour)},
		"family first": {24 * time.Hour, tokenNow.Add(2 * time.Hour), tokenNow.Add(2 * time.Hour)},
		"same moment":  {time.Hour, tokenNow.Add(time.Hour), tokenNow.Add(time.Hour)},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tok := newRefreshToken(t, tt.idle, tt.familyExpires)
			if !tok.ExpiresAt.Equal(tt.want) || !tok.FamilyExpiresAt.Equal(tt.familyExpires) {
				t.Errorf("ExpiresAt = %v, FamilyExpiresAt = %v, want %v and %v", tok.ExpiresAt, tok.FamilyExpiresAt, tt.want, tt.familyExpires)
			}
		})
	}
}

func TestNewRefreshTokenValidation(t *testing.T) {
	user, family := newID(t), newID(t)
	for name, tt := range map[string]struct {
		hash          string
		idle          time.Duration
		familyExpires time.Time
	}{
		"empty hash":         {"", time.Hour, tokenNow.Add(time.Hour)},
		"zero idle":          {"h", 0, tokenNow.Add(time.Hour)},
		"family already out": {"h", time.Hour, tokenNow},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := entity.NewRefreshToken(user, family, tt.hash, tokenNow, tt.idle, tt.familyExpires); !errors.Is(err, domainerr.ErrValidation) {
				t.Errorf("got %v, want a validation error", err)
			}
		})
	}
	tok := newRefreshToken(t, time.Hour, tokenNow.Add(time.Hour))
	if tok.ID.IsZero() || tok.UsedAt != nil || tok.RevokedAt != nil {
		t.Errorf("a new token has an ID and is neither used nor revoked: %+v", tok)
	}
}

func TestRefreshTokenUsableAtTheBoundaries(t *testing.T) {
	tok := newRefreshToken(t, time.Hour, tokenNow.Add(24*time.Hour))
	tests := map[string]struct {
		at   time.Time
		want bool
	}{
		"when issued":       {tokenNow, true},
		"a second before":   {tok.ExpiresAt.Add(-time.Second), true},
		"exactly at expiry": {tok.ExpiresAt, false},
		"after expiry":      {tok.ExpiresAt.Add(time.Second), false},
	}
	for name, tt := range tests {
		if got := tok.Usable(tt.at); got != tt.want {
			t.Errorf("%s: Usable = %v, want %v", name, got, tt.want)
		}
	}
}

func TestRefreshTokenUsedAndRevokedAreNotUsableAndWerePresented(t *testing.T) {
	fresh := newRefreshToken(t, time.Hour, tokenNow.Add(24*time.Hour))
	if fresh.WasPresented() {
		t.Error("a fresh token was not presented")
	}

	used := fresh
	used.MarkUsed(tokenNow.Add(time.Minute))
	if used.UsedAt == nil || !used.UsedAt.Equal(tokenNow.Add(time.Minute)) || used.Usable(tokenNow.Add(2*time.Minute)) || !used.WasPresented() {
		t.Errorf("used token: %+v", used)
	}

	revoked := fresh
	revoked.Revoke(tokenNow.Add(time.Minute))
	if revoked.RevokedAt == nil || revoked.Usable(tokenNow.Add(2*time.Minute)) || !revoked.WasPresented() {
		t.Errorf("revoked token: %+v", revoked)
	}
}
