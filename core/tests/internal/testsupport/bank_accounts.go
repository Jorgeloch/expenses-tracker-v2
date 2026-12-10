package testsupport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryBankAccounts implements repository.IBankAccountRepository.
type InMemoryBankAccounts struct{ Table[entity.BankAccount] }

func ownedAccount(userID, id valueobject.ID) func(entity.BankAccount) bool {
	return func(a entity.BankAccount) bool { return a.ID == id && a.UserID == userID }
}

// Create implements repository.IBankAccountRepository.
func (r *InMemoryBankAccounts) Create(ctx context.Context, a entity.BankAccount) error {
	r.insert(ctx, a)
	return nil
}

// FindByID implements repository.IBankAccountRepository.
func (r *InMemoryBankAccounts) FindByID(_ context.Context, userID, id valueobject.ID) (entity.BankAccount, error) {
	if a, ok := r.first(ownedAccount(userID, id)); ok {
		return a, nil
	}
	return entity.BankAccount{}, notFound("bank account")
}

// ListByUser implements repository.IBankAccountRepository.
func (r *InMemoryBankAccounts) ListByUser(_ context.Context, userID valueobject.ID, page repository.Page) (repository.Paged[entity.BankAccount], error) {
	return pageOf(r.live(func(a entity.BankAccount) bool { return a.UserID == userID }), page), nil
}

// Update implements repository.IBankAccountRepository.
func (r *InMemoryBankAccounts) Update(_ context.Context, a entity.BankAccount) error {
	return found(r.replace(ownedAccount(a.UserID, a.ID), func(v *entity.BankAccount) { *v = a }), "bank account")
}

// SoftDelete implements repository.IBankAccountRepository.
func (r *InMemoryBankAccounts) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	return found(r.softDelete(ctx, ownedAccount(userID, id)), "bank account")
}
