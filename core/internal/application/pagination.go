package application

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

const (
	// DefaultPageSize is the page size of listings that don't send one.
	DefaultPageSize = 20
	// MaxPageSize caps the page size of listings.
	MaxPageSize = 100
	// MaxPageNumber keeps offsets far from overflowing.
	MaxPageNumber = 1_000_000
)

// PageRequest is a validated page selection.
type PageRequest struct {
	Number int
	Size   int
}

// ParsePage validates the page selection of a listing, filling in the defaults.
func ParsePage(in dto.PageRequestDTO) (PageRequest, error) {
	p := PageRequest{Number: 1, Size: DefaultPageSize}
	if in.Page != nil {
		p.Number = *in.Page
	}
	if in.PageSize != nil {
		p.Size = *in.PageSize
	}
	if p.Number < 1 || p.Number > MaxPageNumber {
		return PageRequest{}, domainerr.Validation("page must be between 1 and %d", MaxPageNumber)
	}
	if p.Size < 1 || p.Size > MaxPageSize {
		return PageRequest{}, domainerr.Validation("pageSize must be between 1 and %d", MaxPageSize)
	}
	return p, nil
}

// Repository is the page as the repositories take it.
func (p PageRequest) Repository() repository.Page {
	return repository.Page{Offset: (p.Number - 1) * p.Size, Limit: p.Size}
}

// ToPageDTO builds the page of items out of total.
func ToPageDTO[T any](items []T, p PageRequest, total int64) dto.PageDTO[T] {
	if items == nil {
		items = []T{}
	}
	return dto.PageDTO[T]{
		Items:      items,
		Page:       p.Number,
		PageSize:   p.Size,
		TotalItems: total,
		TotalPages: int((total + int64(p.Size) - 1) / int64(p.Size)),
	}
}

// MapPage converts a repository page into a page DTO, mapping each item.
func MapPage[E, T any](paged repository.Paged[E], p PageRequest, mapItem func(E) T) dto.PageDTO[T] {
	items := make([]T, len(paged.Items))
	for i, e := range paged.Items {
		items[i] = mapItem(e)
	}
	return ToPageDTO(items, p, paged.Total)
}

// SlicePage pages a listing computed in memory (recurrence occurrences, series).
func SlicePage[T any](all []T, p PageRequest) dto.PageDTO[T] {
	start := min(len(all), (p.Number-1)*p.Size)
	end := min(len(all), start+p.Size)
	return ToPageDTO(all[start:end:end], p, int64(len(all)))
}
