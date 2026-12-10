package authsession_test

import (
	"context"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/authsession"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

const (
	accessTTL = 15 * time.Minute
	idleTTL   = 24 * time.Hour
	maxTTL    = 7 * 24 * time.Hour
)

var start = time.Date(2026, time.December, 9, 12, 0, 0, 0, time.UTC)

// fakeTokens issues "token-<user id>".
type fakeTokens struct{}

func (fakeTokens) Issue(id valueobject.ID) (string, error) { return "token-" + id.String(), nil }

type fixture struct {
	repo   *testsupport.InMemoryRefreshTokens
	issuer authsession.Issuer
	now    time.Time
}

func newFixture() *fixture {
	f := &fixture{repo: &testsupport.InMemoryRefreshTokens{}, now: start}
	f.issuer = authsession.Issuer{
		Tokens: fakeTokens{}, Refresh: &testsupport.SequentialRefreshTokens{}, Repo: f.repo,
		Clock: func() time.Time { return f.now }, AccessTTL: accessTTL, IdleTTL: idleTTL, MaxTTL: maxTTL,
	}
	return f
}

func TestStartStoresOnlyTheHashInANewFamily(t *testing.T) {
	f := newFixture()
	user := testsupport.MustID(t, "0190a000-0000-7000-8000-000000000001")

	first, err := f.issuer.Start(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.issuer.Start(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}

	if first.Token != "token-"+user.String() || first.RefreshToken != "refresh-1" {
		t.Errorf("session = %+v", first)
	}
	if !first.ExpiresAt.Equal(start.Add(accessTTL)) || !first.RefreshExpiresAt.Equal(start.Add(idleTTL)) {
		t.Errorf("expiries = %v and %v", first.ExpiresAt, first.RefreshExpiresAt)
	}
	stored := f.repo.OfUser(user)
	if len(stored) != 2 {
		t.Fatalf("%d tokens stored, want 2", len(stored))
	}
	if stored[0].TokenHash != "hash:refresh-1" || stored[0].TokenHash == first.RefreshToken {
		t.Errorf("stored hash %q must be the hash, never the secret", stored[0].TokenHash)
	}
	if stored[0].FamilyID == stored[1].FamilyID || stored[0].FamilyID.IsZero() {
		t.Error("every login starts its own family")
	}
	if !stored[0].FamilyExpiresAt.Equal(start.Add(maxTTL)) {
		t.Errorf("family expires %v, want login + max lifetime", stored[0].FamilyExpiresAt)
	}
	if second.RefreshToken == first.RefreshToken {
		t.Error("two logins must get different refresh tokens")
	}
	if f.repo.CreatedBy(stored[0].ID) != user {
		t.Error("created_by must be the user, although the login is unauthenticated")
	}
}

func TestRotateKeepsTheFamilyAndItsAbsoluteExpiry(t *testing.T) {
	f := newFixture()
	user := testsupport.MustID(t, "0190a000-0000-7000-8000-000000000001")
	if _, err := f.issuer.Start(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	old := f.repo.OfUser(user)[0]

	f.now = start.Add(6 * 24 * time.Hour)
	out, err := f.issuer.Rotate(context.Background(), old)
	if err != nil {
		t.Fatal(err)
	}

	tokens := f.repo.OfUser(user)
	if len(tokens) != 2 {
		t.Fatalf("%d tokens, want the old and its successor", len(tokens))
	}
	prev, next := tokens[0], tokens[1]
	if prev.UsedAt == nil || !prev.UsedAt.Equal(f.now) {
		t.Errorf("the old token must be marked used now: %+v", prev)
	}
	if next.FamilyID != old.FamilyID || !next.FamilyExpiresAt.Equal(old.FamilyExpiresAt) || next.UserID != user {
		t.Errorf("successor %+v must stay in family %v ending %v", next, old.FamilyID, old.FamilyExpiresAt)
	}
	if !next.ExpiresAt.Equal(old.FamilyExpiresAt) {
		t.Errorf("successor expires %v, want capped at the family's end %v", next.ExpiresAt, old.FamilyExpiresAt)
	}
	if out.RefreshToken != "refresh-2" || next.TokenHash != "hash:refresh-2" || !out.RefreshExpiresAt.Equal(next.ExpiresAt) {
		t.Errorf("session = %+v", out)
	}
	if !out.ExpiresAt.Equal(f.now.Add(accessTTL)) || out.Token != "token-"+user.String() {
		t.Errorf("access token = %q until %v", out.Token, out.ExpiresAt)
	}
	if f.repo.CreatedBy(next.ID) != user {
		t.Error("created_by of the successor must be the user")
	}
}
