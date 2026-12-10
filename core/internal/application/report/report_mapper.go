package report

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/report/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
)

func toTagTotalDTO(t entity.Tag, total service.TagTotal) dto.TagTotalDTO {
	return dto.TagTotalDTO{
		TagID: t.ID.String(), Name: t.Name, Color: t.Color, IsPerson: t.IsPerson,
		Expenses: total.Expenses.String(), Incomes: total.Incomes.String(),
	}
}
