package dto

import "time"

// EraseDeletedAccountsRequestDTO selects the accounts to erase: the ones soft-deleted
// before Before. Operator-only (cmd/accounts), not part of the HTTP API.
type EraseDeletedAccountsRequestDTO struct {
	Before time.Time
}
