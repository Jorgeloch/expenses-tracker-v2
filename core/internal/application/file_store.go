package application

import "io"

// FileStore keeps uploaded files on local disk while they are processed.
type FileStore interface {
	// SaveTemp copies r to a new private file and returns its path. It fails with
	// domainerr.ErrValidation when r has more than maxBytes bytes.
	SaveTemp(r io.Reader, maxBytes int64) (string, error)
	// Remove deletes a file returned by SaveTemp; a missing file isn't an error.
	Remove(path string)
}
