package application_test

import (
	"errors"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

func TestParsePage(t *testing.T) {
	p, err := application.ParsePage(dto.PageRequestDTO{})
	if err != nil || p.Number != 1 || p.Size != application.DefaultPageSize {
		t.Errorf("defaults = %+v, %v", p, err)
	}
	p, _ = application.ParsePage(dto.PageRequestDTO{Page: ts.Ptr(3), PageSize: ts.Ptr(25)})
	if r := p.Repository(); r.Offset != 50 || r.Limit != 25 || r.IsAll() {
		t.Errorf("page 3 of 25 = %+v", r)
	}
	for _, bad := range []dto.PageRequestDTO{
		{Page: ts.Ptr(-1)}, {PageSize: ts.Ptr(-5)}, {PageSize: ts.Ptr(application.MaxPageSize + 1)}, {Page: ts.Ptr(application.MaxPageNumber + 1)},
	} {
		if _, err := application.ParsePage(bad); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%+v: %v, want a validation error", bad, err)
		}
	}
}

func TestPageDTOs(t *testing.T) {
	all := []int{1, 2, 3, 4, 5}
	p := application.PageRequest{Number: 2, Size: 2}
	got := application.SlicePage(all, p)
	if len(got.Items) != 2 || got.Items[0] != 3 || got.TotalItems != 5 || got.TotalPages != 3 || got.Page != 2 || got.PageSize != 2 {
		t.Errorf("page 2 = %+v", got)
	}
	past := application.SlicePage(all, application.PageRequest{Number: 9, Size: 2})
	if past.Items == nil || len(past.Items) != 0 || past.TotalItems != 5 || past.TotalPages != 3 {
		t.Errorf("a page past the end has no items and the totals: %+v", past)
	}
	empty := application.ToPageDTO[int](nil, application.PageRequest{Number: 1, Size: 20}, 0)
	if empty.Items == nil || empty.TotalPages != 0 {
		t.Errorf("no items = %+v (items must be [], not null)", empty)
	}
	mapped := application.MapPage(repository.Paged[int]{Items: []int{7}, Total: 41}, application.PageRequest{Number: 3, Size: 20},
		func(i int) string { return string(rune('a' + i)) })
	if len(mapped.Items) != 1 || mapped.Items[0] != "h" || mapped.TotalPages != 3 {
		t.Errorf("mapped = %+v", mapped)
	}
}

func TestParsePageExplicitValuesMustBeInRange(t *testing.T) {
	for _, bad := range []dto.PageRequestDTO{{Page: ts.Ptr(0)}, {PageSize: ts.Ptr(0)}, {Page: ts.Ptr(0), PageSize: ts.Ptr(0)}} {
		if _, err := application.ParsePage(bad); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("explicit zero %+v: %v, want a validation error", bad, err)
		}
	}
	p, err := application.ParsePage(dto.PageRequestDTO{Page: nil, PageSize: nil})
	if err != nil || p.Number != 1 || p.Size != application.DefaultPageSize {
		t.Errorf("nil = defaults: %+v, %v", p, err)
	}
	p, err = application.ParsePage(dto.PageRequestDTO{Page: ts.Ptr(2), PageSize: ts.Ptr(application.MaxPageSize)})
	if err != nil || p.Number != 2 || p.Size != application.MaxPageSize {
		t.Errorf("valid = %+v, %v", p, err)
	}
}
