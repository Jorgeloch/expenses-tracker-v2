package tempfiles_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/tempfiles"
)

func TestStore(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "uploads")
	s, err := tempfiles.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(dir); info.Mode().Perm() != 0o700 {
		t.Errorf("dir mode = %v, want 0700", info.Mode().Perm())
	}

	path, err := s.SaveTemp(strings.NewReader("%PDF-1.7"), 100)
	if err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 || filepath.Dir(path) != dir {
		t.Errorf("file %s mode %v", path, info.Mode().Perm())
	}

	if _, err := s.SaveTemp(strings.NewReader(strings.Repeat("x", 101)), 100); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("too large = %v, want validation error", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 1 {
		t.Errorf("a rejected file must be deleted; dir has %v", left)
	}

	outside := filepath.Join(t.TempDir(), "keep.pdf")
	_ = os.WriteFile(outside, nil, 0o600)
	s.Remove(outside)
	if _, err := os.Stat(outside); err != nil {
		t.Error("Remove must not touch files outside the store")
	}

	s.Remove(path)
	s.Remove(path) // already gone: no error
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Error("file not removed")
	}

	_, _ = s.SaveTemp(strings.NewReader("a"), 10)
	_, _ = s.SaveTemp(strings.NewReader("b"), 10)
	if n, err := s.Clean(); err != nil || n != 2 {
		t.Errorf("Clean = %d, %v", n, err)
	}
}
