package income_test

import (
	"errors"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetIncome(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)
	if got, err := f.get.Execute(ctx, s.ID); err != nil || got.ID != s.ID {
		t.Errorf("get = %+v, %v", got, err)
	}
	other, _ := ts.UserContext(t)
	if _, err := f.get.Execute(other, s.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's income = %v, want not found", err)
	}
}

func TestGetIncomeLoadsTheSeriesTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.tag(t, ctx, "a", false)
	s := f.salary(t, ctx)
	if got, _ := f.get.Execute(ctx, s.ID); got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("untagged = %#v, want []", got.Tags)
	}
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: s.ID, Tags: tagRefs(a)})
	if got, _ := f.get.Execute(ctx, s.ID); len(got.Tags) != 1 || got.Tags[0].Name != "a" {
		t.Errorf("tags = %+v", got.Tags)
	}
}
