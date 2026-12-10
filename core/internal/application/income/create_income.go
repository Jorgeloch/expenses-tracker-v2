package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// CreateIncome records a standalone income or starts a recurring series.
type CreateIncome struct {
	Incomes repository.IIncomeRepository
}

// Execute checks that the recurring flag matches the fields sent.
func (uc CreateIncome) Execute(ctx context.Context, in dto.CreateIncomeRequestDTO) (dto.IncomeDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	amount, err := valueobject.ParseMoney(in.Amount)
	if err != nil {
		return dto.IncomeDTO{}, err
	}

	var income entity.Income
	if in.Recurring {
		if in.Recurrence == nil || in.Date != nil {
			return dto.IncomeDTO{}, domainerr.Validation("a recurring income needs recurrence and no date")
		}
		rule, err := application.ParseRecurrence(*in.Recurrence)
		if err != nil {
			return dto.IncomeDTO{}, err
		}
		income, err = entity.NewRecurringIncome(userID, in.Description, amount, rule)
		if err != nil {
			return dto.IncomeDTO{}, err
		}
	} else {
		if in.Date == nil || in.Recurrence != nil {
			return dto.IncomeDTO{}, domainerr.Validation("a standalone income needs date and no recurrence")
		}
		date, err := valueobject.ParseDate(*in.Date)
		if err != nil {
			return dto.IncomeDTO{}, err
		}
		income, err = entity.NewStandaloneIncome(userID, in.Description, amount, date)
		if err != nil {
			return dto.IncomeDTO{}, err
		}
	}

	if err := uc.Incomes.Create(ctx, income); err != nil {
		return dto.IncomeDTO{}, err
	}
	return toIncomeDTO(income), nil
}
