package expense_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetExpenseIsScopedToTheUser(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "X", Amount: "1", Method: "CASH", Date: "2026-11-01"})

	if got, err := f.get.Execute(ctx, e.ID); err != nil || got.ID != e.ID {
		t.Errorf("get = %+v, %v", got, err)
	}
	other, _ := ts.UserContext(t)
	if _, err := f.get.Execute(other, e.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's expense = %v, want not found", err)
	}
}

func TestGetExpenseLoadsItsTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	b, a := f.tag(t, ctx, "b", false), f.tag(t, ctx, "A", false)
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "X", Amount: "1", Method: "CASH", Date: "2026-11-01"})
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: []appdto.TagRefDTO{{TagID: b.ID.String()}, {TagID: a.ID.String()}}}); err != nil {
		t.Fatal(err)
	}
	got, err := f.get.Execute(ctx, e.ID)
	if err != nil || len(got.Tags) != 2 || got.Tags[0].Name != "A" || got.Tags[1].Name != "b" || got.Tags[0].Source != "MANUAL" {
		t.Errorf("tags = %+v, %v; want sorted by name", got.Tags, err)
	}
	untagged, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "Y", Amount: "1", Method: "CASH", Date: "2026-11-01"})
	if got, _ := f.get.Execute(ctx, untagged.ID); got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("an untagged expense needs tags: [] , got %#v", got.Tags)
	}
}
