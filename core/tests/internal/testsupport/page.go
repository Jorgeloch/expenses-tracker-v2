package testsupport

import (
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// pageOf slices an ordered listing like the real repositories do.
func pageOf[T any](all []T, p repository.Page) repository.Paged[T] {
	total := int64(len(all))
	if p.IsAll() {
		return repository.Paged[T]{Items: all, Total: total}
	}
	start := min(len(all), p.Offset)
	end := min(len(all), start+p.Limit)
	return repository.Paged[T]{Items: all[start:end:end], Total: total}
}

// Items unwraps the items of a listing use case's page: ts.Items(uc.Execute(ctx, req)).
func Items[T any](page appdto.PageDTO[T], err error) ([]T, error) { return page.Items, err }

// Rows unwraps the rows of a repository page: ts.Rows(repo.ListByUser(ctx, id, repository.All)).
func Rows[T any](page repository.Paged[T], err error) ([]T, error) { return page.Items, err }
