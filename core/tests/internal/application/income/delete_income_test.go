package income_test

import (
	"errors"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteIncomeDeletesTheWholeSeries(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)
	_ = f.set.Execute(ctx, dto.SetIncomeOccurrenceRequestDTO{ID: s.ID, Date: "2026-06-05", Skipped: true})
	next, _ := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: s.ID, From: "2026-04-01", Amount: ts.Ptr("5500")})

	// Deleting through the first segment removes both segments and the (moved) override.
	if err := f.delete.Execute(ctx, s.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	for _, id := range []string{s.ID, next.ID} {
		if _, err := f.get.Execute(ctx, id); !errors.Is(err, domainerr.ErrNotFound) {
			t.Errorf("segment %s still visible: %v", id, err)
		}
	}
	if left := f.repos.Overrides.Deleted(func(entity.OccurrenceOverride) bool { return true }); len(left) != 1 {
		t.Errorf("the series' overrides must be soft-deleted, got %d", len(left))
	}
}

func TestDeleteIncomeRemovesTheTagsOfTheSeries(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	f.rule(t, ctx, "salary", f.tag(t, ctx, "Work", false))
	s := f.salary(t, ctx)
	next, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: s.ID, From: "2026-04-01", Amount: ts.Ptr("5500")})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.delete.Execute(ctx, next.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := f.repos.TagAssignments.ListByItems(ctx, user, valueobject.TaggedIncome, []valueobject.ID{ts.MustID(t, s.SeriesID)})
	if len(got) != 0 {
		t.Errorf("%d assignments left after deleting the series", len(got))
	}
}
