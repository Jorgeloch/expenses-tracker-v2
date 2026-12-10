package tag_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCreateTag(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	got, err := f.create.Execute(ctx, dto.CreateTagRequestDTO{Name: "  Luiza ", Color: "#A1B2C3", IsPerson: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == "" || got.Name != "Luiza" || got.Color != "#a1b2c3" || !got.IsPerson {
		t.Errorf("tag = %+v", got)
	}
}

func TestCreateTagDuplicateNameIsAConflict(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.mustCreate(t, ctx, "Luiza", false)
	if _, err := f.create.Execute(ctx, dto.CreateTagRequestDTO{Name: "LUIZA"}); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("duplicate = %v, want conflict", err)
	}
	// Another user may use the name.
	other, _ := ts.UserContext(t)
	if _, err := f.create.Execute(other, dto.CreateTagRequestDTO{Name: "Luiza"}); err != nil {
		t.Errorf("another user: %v", err)
	}
}

func TestCreateTagValidation(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	for name, in := range map[string]dto.CreateTagRequestDTO{
		"no name":   {},
		"bad color": {Name: "x", Color: "red"},
	} {
		if _, err := f.create.Execute(ctx, in); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s = %v, want validation error", name, err)
		}
	}
}

func TestCreateTagNeedsAnActor(t *testing.T) {
	f := newFixture()
	if _, err := f.create.Execute(context.Background(), dto.CreateTagRequestDTO{Name: "x"}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("without an actor = %v, want unauthorized", err)
	}
}
