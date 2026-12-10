package tagrule_test

import (
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListTagRules(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	tag := f.tag(t, ctx, "a", false)
	theirTag := f.tag(t, other, "a", false)

	mk := func(name string, priority int) {
		t.Helper()
		_, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{
			Name: name, Priority: ts.Ptr(priority), Conditions: &dto.RuleConditionsDTO{Description: contains("x")},
			Actions: []appdto.TagRefDTO{ref(tag, nil)},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	mk("low", 5)
	mk("first old", 1)
	mk("first new", 1)
	f.mustCreate(t, other, "theirs", "x", theirTag)

	page, err := f.list.Execute(ctx, dto.ListTagRulesRequestDTO{PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(2)}})
	if err != nil || page.TotalItems != 3 || page.TotalPages != 2 || len(page.Items) != 2 ||
		page.Items[0].Name != "first old" || page.Items[1].Name != "first new" {
		t.Fatalf("page 1 = %+v, %v", page, err)
	}
	page, _ = f.list.Execute(ctx, dto.ListTagRulesRequestDTO{PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(2), PageSize: ts.Ptr(2)}})
	if len(page.Items) != 1 || page.Items[0].Name != "low" {
		t.Errorf("page 2 = %+v", page)
	}
	if _, err := f.list.Execute(ctx, dto.ListTagRulesRequestDTO{PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(-1)}}); !isValidation(err) {
		t.Errorf("bad page = %v", err)
	}
}
