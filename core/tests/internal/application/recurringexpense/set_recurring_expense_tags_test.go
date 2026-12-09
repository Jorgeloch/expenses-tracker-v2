package recurringexpense_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestSetRecurringExpenseTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	lu, plain := f.tag(t, ctx, "Luiza", true), f.tag(t, ctx, "plain", false)
	r := f.rent(t, ctx)
	pct := "40"

	got, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: []appdto.TagRefDTO{
		{TagID: lu.ID.String(), Share: &appdto.ShareDTO{Percent: &pct}}, {TagID: plain.ID.String()},
	}})
	if err != nil || got.ID != r.ID || len(got.Tags) != 2 || *got.Tags[0].Share.Percent != "40.00" {
		t.Fatalf("set = %+v, %v", got, err)
	}
	cleared, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: []appdto.TagRefDTO{}})
	if err != nil || cleared.Tags == nil || len(cleared.Tags) != 0 {
		t.Errorf("[] clears: %#v, %v", cleared.Tags, err)
	}
}

func TestSetRecurringExpenseTagsChecksSharesAgainstTheLatestSegment(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	lu := f.tag(t, ctx, "Luiza", true)
	r := f.rent(t, ctx) // 1800.00
	// The latest segment costs 100.00 from July on.
	next, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("100")})
	if err != nil {
		t.Fatal(err)
	}
	fixed := "150.00"
	// Through the old segment, the share is still measured against 100.00.
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: []appdto.TagRefDTO{{TagID: lu.ID.String(), Share: &appdto.ShareDTO{Amount: &fixed}}}}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("150.00 on a 100.00 series = %v, want validation error", err)
	}
	ok := "100.00"
	got, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: []appdto.TagRefDTO{{TagID: lu.ID.String(), Share: &appdto.ShareDTO{Amount: &ok}}}})
	if err != nil || len(got.Tags) != 1 {
		t.Errorf("100.00 fits: %+v, %v", got, err)
	}
	if again, _ := f.get.Execute(ctx, next.ID); len(again.Tags) != 1 {
		t.Errorf("the other segment has the series' tags: %+v", again.Tags)
	}
}

func TestSetRecurringExpenseTagsErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	r := f.rent(t, ctx)
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("missing tags = %v, want validation error", err)
	}
	if _, err := f.setTags.Execute(other, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: []appdto.TagRefDTO{}}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's = %v, want not found", err)
	}
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: "x", Tags: []appdto.TagRefDTO{}}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("malformed ID = %v, want not found", err)
	}
}
