package valueobject_test

import (
	"slices"
	"testing"

	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestImportStatus(t *testing.T) {
	for _, s := range []vo.ImportStatus{vo.ImportQueued, vo.ImportExtracting, vo.ImportProcessing} {
		if !s.InProgress() || s.Final() {
			t.Errorf("%s is in progress", s)
		}
		if !slices.Contains(vo.ImportFailed.Predecessors(), s) {
			t.Errorf("%s can fail", s)
		}
	}
	for _, s := range []vo.ImportStatus{vo.ImportConcluded, vo.ImportConfirmed, vo.ImportFailed} {
		if s.InProgress() || !s.Final() {
			t.Errorf("%s is final", s)
		}
	}
	if got := vo.ImportConfirmed.Predecessors(); !slices.Equal(got, []vo.ImportStatus{vo.ImportConcluded}) {
		t.Errorf("CONFIRMED comes from %v", got)
	}
	if vo.ImportQueued.Predecessors() != nil {
		t.Error("nothing moves back to QUEUED")
	}
}

func TestMatchStatusAddable(t *testing.T) {
	if !vo.Missing.Addable() || !vo.UnknownCard.Addable() || vo.Matched.Addable() || vo.Extra.Addable() {
		t.Error("only MISSING and UNKNOWN_CARD rows can be added")
	}
}
