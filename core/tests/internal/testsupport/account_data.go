package testsupport

import (
	"context"
	"sync"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryAccountData implements repository.IAccountDataRepository. It records its calls
// and can fail on demand. With Repos set, Erase also soft-deletes the user's rows in the
// fakes (so HTTP tests see an empty account); the scrubbing of text is covered by the
// Postgres tests.
type InMemoryAccountData struct {
	mu sync.Mutex
	// Repos are the fakes to erase; nil records the call only.
	Repos *Repositories
	// Users lets Erase note whether the user was still live when it ran.
	Users *InMemoryUsers

	// EraseErr, PurgeErr and ListErr are returned by the matching method when set.
	EraseErr, PurgeErr, ListErr error
	// DeletedUsers is what ListDeletedUsers returns; LastBefore is the cutoff it got.
	DeletedUsers []valueobject.ID
	LastBefore   time.Time

	// Erased and Purged record the user IDs of the calls, in order.
	Erased, Purged []valueobject.ID
	// LiveWhenErased records, per Erase call, whether the user was live (needs Users).
	LiveWhenErased []bool
}

// Erase implements repository.IAccountDataRepository.
func (r *InMemoryAccountData) Erase(ctx context.Context, userID valueobject.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.EraseErr != nil {
		return r.EraseErr
	}
	r.Erased = append(r.Erased, userID)
	if r.Users != nil {
		_, err := r.Users.FindByID(ctx, userID)
		r.LiveWhenErased = append(r.LiveWhenErased, err == nil)
	}
	if r.Repos != nil {
		r.eraseRows(ctx, userID)
	}
	return nil
}

func (r *InMemoryAccountData) eraseRows(ctx context.Context, userID valueobject.ID) {
	repos := r.Repos
	var incomes, recurring []valueobject.ID
	for _, in := range repos.Incomes.all() {
		if in.UserID == userID {
			incomes = append(incomes, in.ID)
		}
	}
	for _, re := range repos.RecurringExpenses.all() {
		if re.UserID == userID {
			recurring = append(recurring, re.ID)
		}
	}
	repos.Overrides.softDelete(ctx, func(o entity.OccurrenceOverride) bool {
		switch o.ParentKind {
		case entity.OverrideOfIncome:
			return containsID(incomes, o.ParentID)
		default:
			return containsID(recurring, o.ParentID)
		}
	})
	repos.RefreshTokens.revokeAndSoftDelete(ctx, userID)
	repos.TagAssignments.softDelete(ctx, func(a TagAssignmentRow) bool { return a.UserID == userID })
	repos.TagRules.softDelete(ctx, func(t entity.TagRule) bool { return t.UserID == userID })
	repos.Tags.softDelete(ctx, func(t entity.Tag) bool { return t.UserID == userID })
	repos.InvoiceImports.softDelete(ctx, func(i entity.InvoiceImport) bool { return i.UserID == userID })
	repos.Expenses.softDelete(ctx, func(e repository.ExpenseWithInstallments) bool { return e.Expense.UserID == userID })
	repos.Incomes.softDelete(ctx, func(i entity.Income) bool { return i.UserID == userID })
	repos.RecurringExpenses.softDelete(ctx, func(e entity.RecurringExpense) bool { return e.UserID == userID })
	repos.Cards.softDelete(ctx, func(c entity.Card) bool { return c.UserID == userID })
	repos.BankAccounts.softDelete(ctx, func(a entity.BankAccount) bool { return a.UserID == userID })
}

func containsID(ids []valueobject.ID, id valueobject.ID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// ListDeletedUsers implements repository.IAccountDataRepository.
func (r *InMemoryAccountData) ListDeletedUsers(_ context.Context, before time.Time) ([]valueobject.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.LastBefore = before
	if r.ListErr != nil {
		return nil, r.ListErr
	}
	return append([]valueobject.ID(nil), r.DeletedUsers...), nil
}

// Purge implements repository.IAccountDataRepository.
func (r *InMemoryAccountData) Purge(_ context.Context, userID valueobject.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.PurgeErr != nil {
		return r.PurgeErr
	}
	r.Purged = append(r.Purged, userID)
	return nil
}
