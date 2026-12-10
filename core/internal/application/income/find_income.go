package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// findIncome loads the acting user's income by its ID as given in the request.
func findIncome(ctx context.Context, incomes repository.IIncomeRepository, id string) (valueobject.ID, entity.Income, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return valueobject.ID{}, entity.Income{}, err
	}
	incomeID, err := application.ParseResourceID(id, "income")
	if err != nil {
		return valueobject.ID{}, entity.Income{}, err
	}
	income, err := incomes.FindByID(ctx, userID, incomeID)
	return userID, income, err
}
