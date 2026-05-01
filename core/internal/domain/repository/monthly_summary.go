package repository

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type IMonthlySummaryRepository interface {
	GenerateSummary(competence valueobject.YearMonth) (entity.MonthlySummary, error)
}
