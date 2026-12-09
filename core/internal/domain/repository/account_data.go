package repository

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IAccountDataRepository reaches every row a user owns, in every table (LGPD erasure).
// Unlike the other repositories it also sees soft-deleted rows.
type IAccountDataRepository interface {
	// Erase locks the user row, then soft-deletes every row the user owns (live or already
	// deleted; earlier deletions keep their deleted_at/deleted_by) and scrubs its free text.
	// It doesn't touch the users row. Idempotent. domainerr.ErrNotFound when the user is absent.
	Erase(ctx context.Context, userID valueobject.ID) error
	// ListDeletedUsers returns the IDs of accounts soft-deleted before `before`, oldest first.
	ListDeletedUsers(ctx context.Context, before time.Time) ([]valueobject.ID, error)
	// Purge hard-deletes every row of a soft-deleted user, the users row last.
	// domainerr.ErrConflict when the user is live, domainerr.ErrNotFound when absent.
	Purge(ctx context.Context, userID valueobject.ID) error
}
