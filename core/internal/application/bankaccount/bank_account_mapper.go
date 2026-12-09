package bankaccount

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func toBankAccountDTO(a entity.BankAccount) dto.BankAccountDTO {
	return dto.BankAccountDTO{
		ID:         a.ID.String(),
		BankCode:   a.BankCode,
		Nickname:   a.Nickname,
		ClosingDay: a.ClosingDay,
		DueDay:     a.DueDay,
	}
}
