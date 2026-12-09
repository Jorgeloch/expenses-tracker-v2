package income_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestSetIncomeTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, b := f.tag(t, ctx, "a", false), f.tag(t, ctx, "b", true)
	s := f.salary(t, ctx)

	got, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: s.ID, Tags: tagRefs(a, b)})
	if err != nil || got.ID != s.ID || len(got.Tags) != 2 || got.Tags[0].Name != "a" || got.Tags[0].Source != "MANUAL" {
		t.Fatalf("set = %+v, %v", got, err)
	}
	cleared, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: s.ID, Tags: []appdto.TagRefDTO{}})
	if err != nil || cleared.Tags == nil || len(cleared.Tags) != 0 {
		t.Errorf("[] clears: %#v, %v", cleared.Tags, err)
	}
}

func TestSetIncomeTagsOnAnySegmentTagsTheSeries(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.tag(t, ctx, "a", false)
	s := f.salary(t, ctx)
	next, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: s.ID, From: "2026-04-01", Amount: ts.Ptr("5500")})
	if err != nil {
		t.Fatal(err)
	}
	// Tag through the old segment: the new one has the tags too.
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: s.ID, Tags: tagRefs(a)}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{s.ID, next.ID} {
		got, _ := f.get.Execute(ctx, id)
		if len(got.Tags) != 1 || got.Tags[0].Name != "a" {
			t.Errorf("segment %s tags = %+v", id, got.Tags)
		}
	}
}

func TestSetIncomeTagsErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	person := f.tag(t, ctx, "Luiza", true)
	s := f.salary(t, ctx)
	fifty := "50"

	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: s.ID, Tags: []appdto.TagRefDTO{{TagID: person.ID.String(), Share: &appdto.ShareDTO{Percent: &fifty}}}}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("a share on an income = %v, want validation error", err)
	}
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: s.ID}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("missing tags = %v, want validation error", err)
	}
	if _, err := f.setTags.Execute(other, appdto.SetItemTagsRequestDTO{ID: s.ID, Tags: []appdto.TagRefDTO{}}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's income = %v, want not found", err)
	}
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: "nope", Tags: []appdto.TagRefDTO{}}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("malformed ID = %v, want not found", err)
	}
}
