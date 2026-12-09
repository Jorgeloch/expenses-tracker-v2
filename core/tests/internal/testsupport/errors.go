package testsupport

import (
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func notFound(resource string) error { return fmt.Errorf("%w: %s", domainerr.ErrNotFound, resource) }

func found(n int, resource string) error {
	if n == 0 {
		return notFound(resource)
	}
	return nil
}
