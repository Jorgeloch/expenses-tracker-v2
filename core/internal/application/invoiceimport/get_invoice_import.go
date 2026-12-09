package invoiceimport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GetInvoiceImport returns one of the user's imports: its status and, once ready, the
// preview. Clients that can't read the event stream poll it. A CONCLUDED preview also
// carries, on each row that can still be added, the tags the rules would give it now.
type GetInvoiceImport struct {
	Imports repository.IInvoiceImportRepository
	Tagger  tagging.Tagger
}

// Execute loads the import.
func (uc GetInvoiceImport) Execute(ctx context.Context, id string) (dto.InvoiceImportDTO, error) {
	imp, err := findImport(ctx, uc.Imports, id)
	if err != nil {
		return dto.InvoiceImportDTO{}, err
	}
	out := toInvoiceImportDTO(imp)
	if imp.Status != valueobject.ImportConcluded {
		return out, nil
	}
	if err := uc.suggestTags(ctx, imp, &out); err != nil {
		return dto.InvoiceImportDTO{}, err
	}
	return out, nil
}

// suggestTags fills the suggested tags of the addable rows, for the expense confirming
// each of them would create.
func (uc GetInvoiceImport) suggestTags(ctx context.Context, imp entity.InvoiceImport, out *dto.InvoiceImportDTO) error {
	var items []tagging.Item
	var positions []int
	for _, row := range imp.Rows {
		if !row.Match.Addable() {
			continue
		}
		items = append(items, invoiceRowItem(imp.BankAccountID, row))
		positions = append(positions, row.Position)
	}
	if len(items) == 0 {
		return nil
	}
	suggestions, err := uc.Tagger.Suggest(ctx, imp.UserID, items)
	if err != nil {
		return err
	}
	byPosition := make(map[int]int, len(positions))
	for i, p := range positions {
		byPosition[p] = i
	}
	for i := range out.Rows {
		if n, ok := byPosition[out.Rows[i].Position]; ok && len(suggestions[n]) > 0 {
			out.Rows[i].SuggestedTags = suggestions[n]
		}
	}
	return nil
}

// invoiceRowItem describes the expense an addable row becomes, as the rules see it: charged
// to the import's account and, when the card is registered, to the row's card (a card that
// isn't registered yet has none, so rules with a card condition don't match it).
func invoiceRowItem(accountID valueobject.ID, row entity.InvoiceRow) tagging.Item {
	account := accountID
	return tagging.Item{
		Amount: service.InvoiceRowAmount(row.Line),
		Subject: entity.RuleSubject{
			Kind:          valueobject.TaggedExpense,
			BankAccountID: &account,
			CardID:        row.CardID,
			Description:   service.InvoiceRowDescription(row.Line),
		},
	}
}
