package receivable

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// linesOf loads the user's history and the assignments of **every** person tag of the user
// and returns all their receivable lines in chronological order. An income tagged with
// several persons is split among all of them, so the lines of one person depend on the
// others' assignments; callers keep only the lines of the tags they show.
func linesOf(ctx context.Context, h history.Loader, tags repository.ITagRepository, assignments repository.ITagAssignmentRepository,
	clock application.Clock, userID valueobject.ID) ([]service.ReceivableLine, error) {
	person := true
	persons, err := tags.ListByUser(ctx, userID, repository.TagFilter{IsPerson: &person}, repository.All)
	if err != nil || len(persons.Items) == 0 {
		return nil, err
	}
	tagIDs := make([]valueobject.ID, len(persons.Items))
	for i, t := range persons.Items {
		tagIDs[i] = t.ID
	}
	today := clock.Today()
	horizon := valueobject.NewYearMonthFromDate(today).AddMonths(history.MaxMonthsAhead)
	data, err := h.Load(ctx, userID, horizon)
	if err != nil {
		return nil, err
	}
	as, err := assignments.ListByTags(ctx, userID, tagIDs)
	if err != nil {
		return nil, err
	}
	return service.ReceivableLines(service.ReceivableInput{
		Data: data, Assignments: as, Today: today, Horizon: horizon,
	}), nil
}
