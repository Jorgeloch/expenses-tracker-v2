package projection

import (
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func accountNames(accounts []entity.BankAccount) map[valueobject.ID]entity.BankAccount {
	out := make(map[valueobject.ID]entity.BankAccount, len(accounts))
	for _, a := range accounts {
		out[a.ID] = a
	}
	return out
}

func toMonthProjectionDTO(s entity.MonthlySummary, accounts map[valueobject.ID]entity.BankAccount) dto.MonthProjectionDTO {
	b := s.Breakdown
	bills := make([]dto.BillTotalDTO, len(b.Bills))
	for i, bill := range b.Bills {
		a := accounts[bill.BankAccountID]
		bills[i] = dto.BillTotalDTO{
			BankAccountID: bill.BankAccountID.String(),
			BankCode:      a.BankCode,
			Total:         bill.Total.String(),
		}
		if a.Nickname != "" {
			nickname := a.Nickname
			bills[i].Nickname = &nickname
		}
	}
	return dto.MonthProjectionDTO{
		Competence:      s.Competence.String(),
		Status:          string(s.Status),
		PreviousBalance: s.PreviousBalance.String(),
		Income:          s.Income.String(),
		Expenses:        s.Expenses.String(),
		Balance:         s.Balance.String(),
		Breakdown: dto.ProjectionBreakdownDTO{
			Income: dto.IncomeBreakdownDTO{
				Standalone: b.StandaloneIncome.String(),
				Recurring:  b.RecurringIncome.String(),
			},
			Expenses: dto.ExpenseBreakdownDTO{
				Cash:      b.Cash.String(),
				Recurring: b.Recurring.String(),
				Bills:     bills,
				Refunds:   b.Refunds.String(),
			},
		},
	}
}

func toProjectionItemDTO(it service.ProjectionItem) dto.ProjectionItemDTO {
	out := dto.ProjectionItemDTO{
		Kind:          string(it.Kind),
		Date:          valueobject.FormatDate(it.Date),
		Description:   it.Description,
		Amount:        it.Amount.String(),
		SourceID:      it.SourceID.String(),
		BankAccountID: application.FormatOptionalID(it.BankAccountID),
		CardID:        application.FormatOptionalID(it.CardID),
		Overridden:    it.Overridden,
		Refund:        it.Refund,
	}
	if in := it.Installment; in != nil {
		s := fmt.Sprintf("%d/%d", in.Number, in.Total)
		out.Installment = &s
	}
	return out
}
