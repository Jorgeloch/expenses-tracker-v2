package tag_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUpdateTag(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	tag := f.mustCreate(t, ctx, "Luiza", false)
	if _, err := f.update.Execute(ctx, dto.UpdateTagRequestDTO{ID: tag.ID, Color: ts.Ptr("#ffffff")}); err != nil {
		t.Fatal(err)
	}
	got, err := f.update.Execute(ctx, dto.UpdateTagRequestDTO{ID: tag.ID, Name: ts.Ptr("Lu"), IsPerson: ts.Ptr(true)})
	if err != nil || got.Name != "Lu" || got.Color != "#ffffff" || !got.IsPerson {
		t.Fatalf("update = %+v, %v (omitted fields must be kept)", got, err)
	}
	got, err = f.update.Execute(ctx, dto.UpdateTagRequestDTO{ID: tag.ID, Color: ts.Ptr("")})
	if err != nil || got.Color != "" {
		t.Errorf("an empty color clears it: %+v, %v", got, err)
	}
}

func TestUpdateTagErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	a := f.mustCreate(t, ctx, "a", false)
	f.mustCreate(t, ctx, "b", false)

	if _, err := f.update.Execute(ctx, dto.UpdateTagRequestDTO{ID: a.ID, Name: ts.Ptr("B")}); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("duplicate name = %v, want conflict", err)
	}
	if _, err := f.update.Execute(ctx, dto.UpdateTagRequestDTO{ID: a.ID, Name: ts.Ptr(" ")}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("blank name = %v, want validation error", err)
	}
	if _, err := f.update.Execute(other, dto.UpdateTagRequestDTO{ID: a.ID, Name: ts.Ptr("x")}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's tag = %v, want not found", err)
	}
	if _, err := f.update.Execute(ctx, dto.UpdateTagRequestDTO{ID: "nope"}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("malformed ID = %v, want not found", err)
	}
}

func TestUpdateTagPersonToNormal(t *testing.T) {
	share, _ := valueobject.PercentShare(5000)
	notPerson := dto.UpdateTagRequestDTO{IsPerson: ts.Ptr(false)}

	t.Run("refused while an assignment has a share", func(t *testing.T) {
		f := newFixture()
		ctx, user := ts.UserContext(t)
		tag := f.mustCreate(t, ctx, "Luiza", true)
		item, _ := valueobject.GenerateID()
		a, _ := entity.NewTagAssignment(user, valueobject.TaggedExpense, item, ts.MustID(t, tag.ID), valueobject.TagManual, nil, &share)
		_ = f.repos.TagAssignments.Create(ctx, []entity.TagAssignment{a})
		notPerson.ID = tag.ID
		if _, err := f.update.Execute(ctx, notPerson); !errors.Is(err, domainerr.ErrConflict) {
			t.Errorf("= %v, want conflict", err)
		}
	})
	t.Run("refused while a rule action has a share", func(t *testing.T) {
		f := newFixture()
		ctx, user := ts.UserContext(t)
		tag := f.mustCreate(t, ctx, "Luiza", true)
		f.rule(t, ctx, user, []valueobject.ID{ts.MustID(t, tag.ID)}, &share)
		notPerson.ID = tag.ID
		if _, err := f.update.Execute(ctx, notPerson); !errors.Is(err, domainerr.ErrConflict) {
			t.Errorf("= %v, want conflict", err)
		}
	})
	t.Run("allowed without shares", func(t *testing.T) {
		f := newFixture()
		ctx, user := ts.UserContext(t)
		tag := f.mustCreate(t, ctx, "Luiza", true)
		f.rule(t, ctx, user, []valueobject.ID{ts.MustID(t, tag.ID)}, nil)
		item, _ := valueobject.GenerateID()
		a, _ := entity.NewTagAssignment(user, valueobject.TaggedExpense, item, ts.MustID(t, tag.ID), valueobject.TagManual, nil, nil)
		_ = f.repos.TagAssignments.Create(ctx, []entity.TagAssignment{a})
		notPerson.ID = tag.ID
		got, err := f.update.Execute(ctx, notPerson)
		if err != nil || got.IsPerson {
			t.Errorf("= %+v, %v", got, err)
		}
	})
}
