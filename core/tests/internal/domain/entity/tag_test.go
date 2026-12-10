package entity_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func TestNewTag(t *testing.T) {
	user := newID(t)
	tag, err := entity.NewTag(user, "  Mom   and   Dad ", "#A1B2C3", true)
	if err != nil {
		t.Fatal(err)
	}
	if tag.Name != "Mom and Dad" || tag.Color != "#a1b2c3" || !tag.IsPerson || tag.UserID != user || tag.ID.IsZero() {
		t.Errorf("unexpected tag %+v", tag)
	}
	if _, err := entity.NewTag(user, "x", "", false); err != nil {
		t.Errorf("an empty color is valid: %v", err)
	}
	if _, err := entity.NewTag(user, strings.Repeat("é", 50), "", false); err != nil {
		t.Errorf("50 runes are valid: %v", err)
	}
	for name, in := range map[string][2]string{
		"empty name":    {"  ", ""},
		"51 runes":      {strings.Repeat("é", 51), ""},
		"bad color":     {"x", "red"},
		"short color":   {"x", "#fff"},
		"missing hash":  {"x", "a1b2c3"},
		"non hex color": {"x", "#gggggg"},
	} {
		if _, err := entity.NewTag(user, in[0], in[1], false); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s should be a validation error, got %v", name, err)
		}
	}
}

func TestTagChange(t *testing.T) {
	tag, err := entity.NewTag(newID(t), "Luiza", "#a1b2c3", false)
	if err != nil {
		t.Fatal(err)
	}
	name, person, none := "Lu", true, ""
	if err := tag.Change(entity.TagChanges{Name: &name, IsPerson: &person, Color: &none}); err != nil {
		t.Fatal(err)
	}
	if tag.Name != "Lu" || !tag.IsPerson || tag.Color != "" {
		t.Errorf("changes not applied: %+v", tag)
	}
	if err := tag.Change(entity.TagChanges{}); err != nil || tag.Name != "Lu" {
		t.Errorf("nil fields should be kept: %+v, %v", tag, err)
	}

	before := tag
	bad, ok := "bad", "Other"
	err = tag.Change(entity.TagChanges{Name: &ok, Color: &bad})
	if !errors.Is(err, domainerr.ErrValidation) {
		t.Fatalf("expected a validation error, got %v", err)
	}
	if tag != before {
		t.Errorf("an invalid change must leave the tag intact: %+v", tag)
	}
}
