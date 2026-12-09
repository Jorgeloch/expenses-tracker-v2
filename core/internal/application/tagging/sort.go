package tagging

import (
	"slices"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
)

func sortByName(tags []dto.ItemTagDTO) {
	slices.SortStableFunc(tags, func(a, b dto.ItemTagDTO) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
}
