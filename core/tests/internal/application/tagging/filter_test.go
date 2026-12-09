package tagging_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestParseFilter(t *testing.T) {
	a, _ := valueobject.GenerateID()
	b, _ := valueobject.GenerateID()

	if sel, err := tagging.ParseFilter(dto.TagFilterRequestDTO{}); sel != nil || err != nil {
		t.Errorf("empty filter = %+v, %v; want nil", sel, err)
	}
	if sel, err := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: "  "}); sel != nil || err != nil {
		t.Errorf("blank tags = %+v, %v; want nil", sel, err)
	}
	if _, err := tagging.ParseFilter(dto.TagFilterRequestDTO{TagMatch: "some"}); !isValidation(err) {
		t.Errorf("a bad tagMatch is refused even without tags, got %v", err)
	}
	if _, err := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: "nope"}); !isValidation(err) {
		t.Errorf("a malformed ID is a 422, got %v", err)
	}
	if _, err := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: a.String() + ",,"}); !isValidation(err) {
		t.Errorf("an empty element is refused, got %v", err)
	}

	sel, err := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: " " + a.String() + " , " + b.String(), TagMatch: "all"})
	if err != nil || sel == nil || len(sel.TagIDs) != 2 || sel.TagIDs[0] != a || sel.TagIDs[1] != b || sel.Match != valueobject.MatchAllTags {
		t.Errorf("filter = %+v, %v", sel, err)
	}
	if sel, _ := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: a.String()}); sel.Match != valueobject.MatchAnyTag {
		t.Errorf("default match = %q, want any", sel.Match)
	}

	var many []string
	for range tagging.MaxFilterTags {
		id, _ := valueobject.GenerateID()
		many = append(many, id.String())
	}
	if _, err := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: strings.Join(many, ",")}); err != nil {
		t.Errorf("%d tags are valid: %v", len(many), err)
	}
	id, _ := valueobject.GenerateID()
	many = append(many, id.String())
	if _, err := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: strings.Join(many, ",")}); !isValidation(err) {
		t.Errorf("%d tags should be refused, got %v", len(many), fmt.Sprint(err))
	}
}

func TestParseFilterMatchIsCaseSensitive(t *testing.T) {
	a, _ := valueobject.GenerateID()
	for _, m := range []string{"ANY", "All", "ALL"} {
		if _, err := tagging.ParseFilter(dto.TagFilterRequestDTO{Tags: a.String(), TagMatch: m}); !isValidation(err) {
			t.Errorf("tagMatch=%q = %v, want a validation error", m, err)
		}
	}
}
