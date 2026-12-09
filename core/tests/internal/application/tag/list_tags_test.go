package tag_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	f.mustCreate(t, ctx, "carol", true)
	f.mustCreate(t, ctx, "Alice", false)
	f.mustCreate(t, ctx, "bob", true)
	f.mustCreate(t, other, "zed", false)

	page, err := f.list.Execute(ctx, dto.ListTagsRequestDTO{PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(2)}})
	if err != nil || page.TotalItems != 3 || page.TotalPages != 2 || len(page.Items) != 2 || page.Items[0].Name != "Alice" || page.Items[1].Name != "bob" {
		t.Fatalf("page 1 = %+v, %v", page, err)
	}
	page, _ = f.list.Execute(ctx, dto.ListTagsRequestDTO{PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(2), PageSize: ts.Ptr(2)}})
	if len(page.Items) != 1 || page.Items[0].Name != "carol" {
		t.Errorf("page 2 = %+v", page)
	}

	persons, _ := f.list.Execute(ctx, dto.ListTagsRequestDTO{Person: "true"})
	if persons.TotalItems != 2 {
		t.Errorf("person=true = %d tags, want 2", persons.TotalItems)
	}
	normal, _ := f.list.Execute(ctx, dto.ListTagsRequestDTO{Person: "false"})
	if normal.TotalItems != 1 || normal.Items[0].Name != "Alice" {
		t.Errorf("person=false = %+v", normal)
	}
}

func TestListTagsValidation(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	if _, err := f.list.Execute(ctx, dto.ListTagsRequestDTO{Person: "maybe"}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("bad person = %v, want validation error", err)
	}
	if _, err := f.list.Execute(ctx, dto.ListTagsRequestDTO{PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(101)}}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("bad page size = %v, want validation error", err)
	}
}
