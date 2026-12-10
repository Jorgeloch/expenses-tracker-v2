package repository

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IBankAccountRepository persists the users' bank accounts.
type IBankAccountRepository interface {
	Create(ctx context.Context, account entity.BankAccount) error
	FindByID(ctx context.Context, userID, id valueobject.ID) (entity.BankAccount, error)
	// ListByUser returns a page of the user's accounts, oldest first.
	ListByUser(ctx context.Context, userID valueobject.ID, page Page) (Paged[entity.BankAccount], error)
	Update(ctx context.Context, account entity.BankAccount) error
	SoftDelete(ctx context.Context, userID, id valueobject.ID) error
}
