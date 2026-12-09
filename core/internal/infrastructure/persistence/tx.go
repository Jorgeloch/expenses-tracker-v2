package persistence

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

// TxManager implements application.TxManager with GORM transactions.
//
// WithinTx stores the transaction in the context; every repository gets its connection
// through conn(ctx, db), so it joins the transaction automatically. Use cases never see GORM.
type TxManager struct {
	DB *gorm.DB
}

// WithinTx runs fn in a transaction, committing if it returns nil and rolling back otherwise.
// When ctx already carries a transaction, fn simply runs inside it.
func (m TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return m.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// conn returns the transaction carried by ctx, or db otherwise, bound to ctx. The context
// also carries the acting user, which the audit callbacks read.
func conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return db.WithContext(ctx)
}
