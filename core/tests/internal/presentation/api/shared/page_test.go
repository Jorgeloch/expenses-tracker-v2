package shared_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
)

// The OpenAPI page schema must describe what the listings really return.
func TestPageSchemaMatchesPageDTO(t *testing.T) {
	fields := func(v any) []string {
		var out []string
		typ := reflect.TypeOf(v)
		for i := range typ.NumField() {
			name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			out = append(out, name+":"+typ.Field(i).Type.Kind().String())
		}
		slices.Sort(out)
		return out
	}
	doc, real := fields(shared.Page{}), fields(appdto.PageDTO[int]{})
	if !slices.Equal(doc, real) {
		t.Errorf("shared.Page fields %v, dto.PageDTO fields %v", doc, real)
	}
}
