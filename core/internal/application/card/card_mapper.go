package card

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func toCardDTO(c entity.Card) dto.CardDTO {
	return dto.CardDTO{
		ID:            c.ID.String(),
		BankAccountID: c.BankAccountID.String(),
		LastDigits:    c.LastDigits,
		Nickname:      c.Nickname,
	}
}
