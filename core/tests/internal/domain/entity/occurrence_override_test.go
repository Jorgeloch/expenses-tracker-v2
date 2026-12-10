package entity_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func TestNewOccurrenceOverride(t *testing.T) {
	rule := monthly(t, date(2026, 1, 5))
	parent := newID(t)
	bonus, negative := money(t, "6200"), money(t, "-1")

	o, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, parent, rule, date(2026, 3, 5), &bonus, false)
	if err != nil || *o.Amount != bonus || o.Skipped || o.ParentID != parent {
		t.Fatalf("amount override = %+v, %v", o, err)
	}
	if o, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, parent, rule, date(2026, 3, 5), nil, true); err != nil || !o.Skipped {
		t.Fatalf("skip override = %+v, %v", o, err)
	}

	for name, build := range map[string]func() error{
		"not an occurrence": func() error {
			_, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, parent, rule, date(2026, 3, 6), nil, true)
			return err
		},
		"both": func() error {
			_, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, parent, rule, date(2026, 3, 5), &bonus, true)
			return err
		},
		"neither": func() error {
			_, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, parent, rule, date(2026, 3, 5), nil, false)
			return err
		},
		"negative": func() error {
			_, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, parent, rule, date(2026, 3, 5), &negative, false)
			return err
		},
	} {
		if err := build(); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
