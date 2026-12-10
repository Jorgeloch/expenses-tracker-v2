package dto

import "time"

// PurgeDeletedAccountsRequestDTO selects the accounts to hard-delete: the ones soft-deleted
// before Before. Operator-only (cmd/accounts), not part of the HTTP API.
type PurgeDeletedAccountsRequestDTO struct {
	Before time.Time
}
