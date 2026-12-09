// Package tempfiles keeps uploaded files in a private directory while they are processed.
package tempfiles

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

const filePattern = "invoice-*.pdf"

// Store implements application.FileStore in a directory only this user can read.
type Store struct {
	dir string
}

var _ application.FileStore = Store{}

// NewStore creates (if needed) the directory with mode 0700.
func NewStore(dir string) (Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Store{}, err
	}
	return Store{dir: dir}, os.Chmod(dir, 0o700)
}

// Dir is where the files are kept.
func (s Store) Dir() string { return s.dir }

// SaveTemp implements application.FileStore.
func (s Store) SaveTemp(r io.Reader, maxBytes int64) (string, error) {
	f, err := os.CreateTemp(s.dir, filePattern) // mode 0600
	if err != nil {
		return "", err
	}
	n, err := io.Copy(f, io.LimitReader(r, maxBytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxBytes {
		err = domainerr.Validation("the file is larger than %d MiB", maxBytes>>20)
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// Remove implements application.FileStore. It only deletes files inside the store.
func (s Store) Remove(path string) {
	if rel, err := filepath.Rel(s.dir, path); err != nil || strings.HasPrefix(rel, "..") {
		return
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("removing an uploaded file", "error", err)
	}
}

// Clean deletes files left by a previous run (e.g. after a crash) and returns how many.
func (s Store) Clean() (int, error) {
	paths, err := filepath.Glob(filepath.Join(s.dir, filePattern))
	if err != nil {
		return 0, err
	}
	for _, p := range paths {
		s.Remove(p)
	}
	return len(paths), nil
}
