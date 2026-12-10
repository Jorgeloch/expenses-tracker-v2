package entity_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestNewTagAssignment(t *testing.T) {
	user, item, tag, rule := newID(t), newID(t), newID(t), newID(t)
	share, _ := valueobject.PercentShare(5000)
	a, err := entity.NewTagAssignment(user, valueobject.TaggedExpense, item, tag, valueobject.TagRule, &rule, &share)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID.IsZero() || a.UserID != user || a.Kind != valueobject.TaggedExpense || a.ItemID != item ||
		a.TagID != tag || a.Source != valueobject.TagRule || a.RuleID == nil || *a.RuleID != rule || a.Share == nil || a.Share.Bps != 5000 {
		t.Errorf("unexpected assignment %+v", a)
	}
	b, _ := entity.NewTagAssignment(user, valueobject.TaggedExpense, item, tag, valueobject.TagManual, nil, nil)
	if b.ID == a.ID {
		t.Error("each assignment needs a fresh ID")
	}
}
