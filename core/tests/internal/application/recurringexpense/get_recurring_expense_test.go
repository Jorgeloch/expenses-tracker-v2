package recurringexpense_test

import (
	"errors"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetRecurringExpense(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)
	if got, err := f.get.Execute(ctx, r.ID); err != nil || got.ID != r.ID {
		t.Errorf("get = %+v, %v", got, err)
	}
	other, _ := ts.UserContext(t)
	if _, err := f.get.Execute(other, r.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's expense = %v, want not found", err)
	}
}

func TestGetRecurringExpenseLoadsTheSeriesTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.tag(t, ctx, "a", false)
	r := f.rent(t, ctx)
	if got, _ := f.get.Execute(ctx, r.ID); got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("untagged = %#v, want []", got.Tags)
	}
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: tagRefs(a)})
	if got, _ := f.get.Execute(ctx, r.ID); len(got.Tags) != 1 || got.Tags[0].Name != "a" {
		t.Errorf("tags = %+v", got.Tags)
	}
}
