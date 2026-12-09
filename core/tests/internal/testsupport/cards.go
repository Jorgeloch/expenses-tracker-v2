package testsupport

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryCards implements repository.ICardRepository, including the unique last digits
// per account among live cards.
type InMemoryCards struct{ Table[entity.Card] }

func ownedCard(userID, id valueobject.ID) func(entity.Card) bool {
	return func(c entity.Card) bool { return c.ID == id && c.UserID == userID }
}

func (r *InMemoryCards) digitsTaken(c entity.Card) bool {
	return len(r.live(func(o entity.Card) bool {
		return o.ID != c.ID && o.BankAccountID == c.BankAccountID && o.LastDigits == c.LastDigits
	})) > 0
}

var errCardConflict = fmt.Errorf("%w: the bank account already has a card with these last digits", domainerr.ErrConflict)

// Create implements repository.ICardRepository.
func (r *InMemoryCards) Create(ctx context.Context, c entity.Card) error {
	if r.digitsTaken(c) {
		return errCardConflict
	}
	r.insert(ctx, c)
	return nil
}

// FindByID implements repository.ICardRepository.
func (r *InMemoryCards) FindByID(_ context.Context, userID, id valueobject.ID) (entity.Card, error) {
	if c, ok := r.first(ownedCard(userID, id)); ok {
		return c, nil
	}
	return entity.Card{}, notFound("card")
}

// ListByBankAccount implements repository.ICardRepository.
func (r *InMemoryCards) ListByBankAccount(_ context.Context, userID, accountID valueobject.ID, page repository.Page) (repository.Paged[entity.Card], error) {
	cards := r.live(func(c entity.Card) bool { return c.UserID == userID && c.BankAccountID == accountID })
	slices.SortStableFunc(cards, func(a, b entity.Card) int { return strings.Compare(a.LastDigits, b.LastDigits) })
	return pageOf(cards, page), nil
}

// Update implements repository.ICardRepository.
func (r *InMemoryCards) Update(_ context.Context, c entity.Card) error {
	if r.digitsTaken(c) {
		return errCardConflict
	}
	return found(r.replace(ownedCard(c.UserID, c.ID), func(v *entity.Card) { *v = c }), "card")
}

// SoftDelete implements repository.ICardRepository.
func (r *InMemoryCards) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	return found(r.softDelete(ctx, ownedCard(userID, id)), "card")
}

// SoftDeleteByBankAccount implements repository.ICardRepository.
func (r *InMemoryCards) SoftDeleteByBankAccount(ctx context.Context, userID, accountID valueobject.ID) error {
	r.softDelete(ctx, func(c entity.Card) bool { return c.UserID == userID && c.BankAccountID == accountID })
	return nil
}
