package tagrule_test

import (
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetTagRule(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	rule := f.mustCreate(t, ctx, "r", "x", f.tag(t, ctx, "a", false))

	got, err := f.get.Execute(ctx, rule.ID)
	if err != nil || got.ID != rule.ID || got.Name != "r" || len(got.Actions) != 1 {
		t.Errorf("get = %+v, %v", got, err)
	}
	if _, err := f.get.Execute(other, rule.ID); !isNotFound(err) {
		t.Errorf("another user's rule = %v", err)
	}
	if _, err := f.get.Execute(ctx, "nope"); !isNotFound(err) {
		t.Errorf("malformed ID = %v", err)
	}
}
