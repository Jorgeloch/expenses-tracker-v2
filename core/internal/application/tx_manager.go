package application

import "context"

// TxManager runs a function inside a database transaction.
//
// Repositories called with the ctx passed to fn take part in the transaction. Nested calls
// reuse the outer transaction. If fn returns an error, everything is rolled back.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
