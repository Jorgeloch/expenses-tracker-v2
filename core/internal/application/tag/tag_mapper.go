package tag

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func toTagDTO(t entity.Tag) dto.TagDTO {
	return dto.TagDTO{ID: t.ID.String(), Name: t.Name, Color: t.Color, IsPerson: t.IsPerson}
}
