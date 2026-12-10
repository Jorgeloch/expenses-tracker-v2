package projection

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// MaxMonthsAhead is how far past the current month the projection goes.
const MaxMonthsAhead = history.MaxMonthsAhead

// loader reads everything the projection needs; it is the shared history loader.
type loader history.Loader

// items loads the user's whole history up to the end of `until` and turns it into
// projection items.
func (l loader) items(ctx context.Context, userID valueobject.ID, until valueobject.YearMonth) ([]service.ProjectionItem, []entity.BankAccount, error) {
	data, err := history.Loader(l).Load(ctx, userID, until)
	if err != nil {
		return nil, nil, err
	}
	return service.ProjectionItems(data, until), data.Accounts, nil
}

// bounds are the first and last months the user can see: the month of the first record
// (or the current month, when earlier or without records) and the current month plus
// MaxMonthsAhead.
func bounds(items []service.ProjectionItem, current valueobject.YearMonth) (first, last valueobject.YearMonth) {
	first = current
	if f, ok := service.FirstCompetence(items); ok && f.Before(current) {
		first = f
	}
	return first, current.AddMonths(MaxMonthsAhead)
}

func accountIDs(accounts []entity.BankAccount) []valueobject.ID {
	ids := make([]valueobject.ID, len(accounts))
	for i, a := range accounts {
		ids[i] = a.ID
	}
	return ids
}
