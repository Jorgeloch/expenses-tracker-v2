package user_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func refreshWith(f fixture, token string) (dto.RefreshSessionResponseDTO, error) {
	return f.refresh.Execute(context.Background(), dto.RefreshSessionRequestDTO{RefreshToken: token})
}

func TestRefreshSessionRotates(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	id := idOf(t, reg.User)

	f.clock.now = f.clock.now.Add(10 * time.Minute)
	out, err := refreshWith(f, reg.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}

	if out.Token != "token-"+id.String() || out.RefreshToken == "" || out.RefreshToken == reg.RefreshToken {
		t.Errorf("response = %+v", out)
	}
	if !out.ExpiresAt.Equal(f.clock.now.Add(accessTTL)) || !out.RefreshExpiresAt.Equal(f.clock.now.Add(idleTTL)) {
		t.Errorf("expiries = %v, %v", out.ExpiresAt, out.RefreshExpiresAt)
	}
	tokens := f.tokens.OfUser(id)
	if len(tokens) != 2 {
		t.Fatalf("%d tokens, want 2", len(tokens))
	}
	old, next := tokens[0], tokens[1]
	if old.UsedAt == nil || old.RevokedAt != nil {
		t.Errorf("the presented token must be used, not revoked: %+v", old)
	}
	if next.FamilyID != old.FamilyID || !next.Usable(f.clock.now) || next.TokenHash == old.TokenHash {
		t.Errorf("successor %+v must be usable and in the same family as %+v", next, old)
	}
	if f.tokens.CreatedBy(next.ID) != id {
		t.Error("created_by of the successor must be the user")
	}
	// The successor refreshes in turn; the presented one is spent.
	if _, err := refreshWith(f, out.RefreshToken); err != nil {
		t.Errorf("refreshing with the successor: %v", err)
	}
}

func TestRefreshSessionRejectsWhatIsNotUsable(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")

	if _, err := refreshWith(f, "never-issued"); !errors.Is(err, user.ErrInvalidRefreshToken) || !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("unknown token = %v, want ErrInvalidRefreshToken (an unauthorized error)", err)
	}
	if _, err := refreshWith(f, ""); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("empty token = %v, want ErrInvalidRefreshToken", err)
	}

	f.clock.now = f.clock.now.Add(idleTTL) // exactly the idle expiry
	if _, err := refreshWith(f, reg.RefreshToken); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("idle for a day = %v, want ErrInvalidRefreshToken", err)
	}
}

func TestRefreshSessionStopsAtTheFamilyMaximum(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	start := f.clock.now

	token := reg.RefreshToken
	for range 7 { // 7 refreshes of 23 h: 161 h, still inside the 168 h of the family
		f.clock.now = f.clock.now.Add(23 * time.Hour)
		out, err := refreshWith(f, token)
		if err != nil {
			t.Fatalf("refresh at %v: %v", f.clock.now.Sub(start), err)
		}
		token = out.RefreshToken
		if limit := start.Add(maxTTL); out.RefreshExpiresAt.After(limit) {
			t.Fatalf("a refresh token expires %v, after the family's end %v", out.RefreshExpiresAt, limit)
		}
	}
	// The last token was capped at 168 h; at 184 h it is gone although it was never idle for a day.
	f.clock.now = start.Add(184 * time.Hour)
	if _, err := refreshWith(f, token); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("past the family maximum = %v, want ErrInvalidRefreshToken", err)
	}
}

func TestRefreshSessionReuseRevokesTheFamily(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	id := idOf(t, reg.User)
	other := f.mustRegister(t, "other@example.com")

	out, err := refreshWith(f, reg.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	// The old token shows up again (stolen and replayed, or a second client).
	if _, err := refreshWith(f, reg.RefreshToken); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Fatalf("reuse = %v, want ErrInvalidRefreshToken", err)
	}

	for _, tok := range f.tokens.OfUser(id) {
		if tok.RevokedAt == nil {
			t.Errorf("token %v of the family wasn't revoked", tok.ID)
		}
	}
	if _, err := refreshWith(f, out.RefreshToken); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("the successor must be dead after the reuse, got %v", err)
	}
	if _, err := refreshWith(f, other.RefreshToken); err != nil {
		t.Errorf("another user's session must be untouched: %v", err)
	}
}

func TestRefreshSessionRevokedTokenIsReuse(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	if err := f.logout.Execute(context.Background(), dto.LogoutUserRequestDTO{RefreshToken: reg.RefreshToken}); err != nil {
		t.Fatal(err)
	}
	if _, err := refreshWith(f, reg.RefreshToken); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("revoked token = %v, want ErrInvalidRefreshToken", err)
	}
}

func TestRefreshSessionDeletedAccount(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	id := idOf(t, reg.User)
	if err := f.users.SoftDelete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := refreshWith(f, reg.RefreshToken); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("deleted account = %v, want ErrInvalidRefreshToken", err)
	}
	if n := len(f.tokens.OfUser(id)); n != 1 {
		t.Errorf("no successor may be issued for a deleted account, have %d tokens", n)
	}
}

// recordingTx runs fn like NoTx and remembers how each transaction ended.
type recordingTx struct{ results *[]error }

func (r recordingTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)
	*r.results = append(*r.results, err)
	return err
}

// The revocation after a reuse must run in a transaction of its own that commits, because
// the transaction of the failed call rolls back.
func TestRefreshSessionReuseRevocationHasItsOwnTransaction(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	if _, err := refreshWith(f, reg.RefreshToken); err != nil {
		t.Fatal(err)
	}

	var results []error
	uc := f.refresh
	uc.Tx = recordingTx{&results}
	if _, err := uc.Execute(context.Background(), dto.RefreshSessionRequestDTO{RefreshToken: reg.RefreshToken}); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Fatalf("reuse = %v", err)
	}
	if len(results) != 2 || results[0] == nil || results[1] != nil {
		t.Errorf("transactions ended with %v, want the failed attempt then a committed revocation", results)
	}
}

var _ application.TxManager = recordingTx{}
