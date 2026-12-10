package receivable

import (
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func toReceivableDTO(t entity.Tag, s service.ReceivableSummary) dto.ReceivableDTO {
	return dto.ReceivableDTO{
		TagID: t.ID.String(), Name: t.Name, Color: t.Color,
		Due: s.Due.String(), Upcoming: s.Upcoming.String(), Repaid: s.Repaid.String(), Balance: s.Balance.String(),
	}
}

func toReceivableLineDTO(l service.ReceivableLine) dto.ReceivableLineDTO {
	it := l.Item
	itemAmount := it.Amount
	if itemAmount.IsNegative() {
		itemAmount = itemAmount.Neg()
	}
	out := dto.ReceivableLineDTO{
		Kind:        string(it.Kind),
		Status:      string(l.Status),
		Date:        valueobject.FormatDate(it.Date),
		Month:       it.Competence.String(),
		Description: it.Description,
		ItemAmount:  itemAmount.String(),
		Amount:      l.Amount.String(),
		Share:       tagging.ToShareDTO(l.Share),
		SourceID:    it.SourceID.String(),
		SeriesID:    application.FormatOptionalID(l.SeriesID),
		Overridden:  it.Overridden,
		Refund:      it.Refund,
	}
	if in := it.Installment; in != nil {
		s := fmt.Sprintf("%d/%d", in.Number, in.Total)
		out.Installment = &s
	}
	return out
}
