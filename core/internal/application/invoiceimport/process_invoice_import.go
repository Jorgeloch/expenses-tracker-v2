package invoiceimport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InterruptedReason is the error of imports stopped by a shutdown or restart.
const InterruptedReason = "the processing was interrupted by a server restart; upload the invoice again"

// ProcessInvoiceImport is the background job of an upload: it runs the parser on the PDF
// (EXTRACTING), matches the rows against the stored transactions (PROCESSING) and saves the
// preview (CONCLUDED), or records why it couldn't (FAILED). Every step is saved and
// published to the hub. The PDF is always deleted at the end.
type ProcessInvoiceImport struct {
	Imports  repository.IInvoiceImportRepository
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
	Expenses repository.IExpenseRepository
	// Recurring and Overrides give the subscriptions charged to the account, so their
	// charges are matched instead of offered again.
	Recurring repository.IRecurringExpenseRepository
	Overrides repository.IOccurrenceOverrideRepository
	Parser    application.InvoiceParser
	Files     application.FileStore
	Hub       application.ProgressHub
}

// Execute processes the import. ctx is the queue's context: canceling it stops the parser,
// and the import fails as interrupted.
func (uc ProcessInvoiceImport) Execute(ctx context.Context, userID, importID valueobject.ID, pdfPath string) {
	defer uc.Files.Remove(pdfPath)

	// Saving the outcome must work even after ctx is canceled by a shutdown.
	store := actor.WithUser(context.WithoutCancel(ctx), userID)
	imp, err := uc.Imports.FindByID(store, userID, importID)
	if errors.Is(err, domainerr.ErrNotFound) {
		// The account was erased while the job waited: nothing to process.
		slog.InfoContext(store, "queued invoice import no longer exists", "import", importID.String())
		return
	}
	if err != nil {
		slog.ErrorContext(store, "loading a queued invoice import", "import", importID.String(), "error", err)
		return
	}

	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(store, "invoice import panicked", "import", importID.String(), "panic", fmt.Sprint(r))
			uc.fail(store, &imp, "internal error while processing the invoice")
		}
	}()

	if err := uc.run(ctx, store, &imp, userID, pdfPath); err != nil {
		uc.fail(store, &imp, uc.reason(ctx, imp, err))
	}
}

func (uc ProcessInvoiceImport) run(ctx, store context.Context, imp *entity.InvoiceImport, userID valueobject.ID, pdfPath string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := uc.advance(store, imp, imp.StartExtracting); err != nil {
		return err
	}
	lines, err := uc.Parser.Parse(ctx, pdfPath)
	if err != nil {
		return err
	}

	if err := uc.advance(store, imp, imp.StartProcessing); err != nil {
		return err
	}
	account, err := uc.Accounts.FindByID(store, userID, imp.BankAccountID)
	if err != nil {
		return err
	}
	cards, err := uc.Cards.ListByBankAccount(store, userID, account.ID, repository.All)
	if err != nil {
		return err
	}
	competence, err := service.ResolveInvoiceCompetence(account, lines, imp.RequestedCompetence)
	if err != nil {
		return err
	}
	// Neighboring bills too: a purchase stored with a closing day set one day off is still
	// matched instead of offered again.
	stored, err := uc.Expenses.ListByBills(store, userID, account.ID, competence.AddMonths(-1), competence.AddMonths(1))
	if err != nil {
		return err
	}
	records := service.BillRecords{Expenses: stored}
	if records.Recurring, records.Overrides, err = uc.recurringOn(store, userID, account.ID, competence); err != nil {
		return err
	}
	rows, err := service.Reconcile(account, cards.Items, lines, records, competence)
	if err != nil {
		return err
	}
	return uc.advance(store, imp, func() error { return imp.Conclude(competence, rows) })
}

// recurringOn loads the recurring expenses charged to the account around the bill, with
// their overrides.
func (uc ProcessInvoiceImport) recurringOn(ctx context.Context, userID, accountID valueobject.ID, competence valueobject.YearMonth) ([]entity.RecurringExpense, []entity.OccurrenceOverride, error) {
	all, err := uc.Recurring.ListInRange(ctx, userID, competence.AddMonths(-2).FirstDay(), competence.AddMonths(2).FirstDay())
	if err != nil {
		return nil, nil, err
	}
	var charged []entity.RecurringExpense
	var ids []valueobject.ID
	for _, re := range all {
		if re.BankAccountID != nil && *re.BankAccountID == accountID {
			charged = append(charged, re)
			ids = append(ids, re.ID)
		}
	}
	if len(ids) == 0 {
		return nil, nil, nil
	}
	overrides, err := uc.Overrides.ListByParents(ctx, entity.OverrideOfRecurringExpense, ids)
	return charged, overrides, err
}

// advance applies a status change, saves it and publishes it.
func (uc ProcessInvoiceImport) advance(store context.Context, imp *entity.InvoiceImport, change func() error) error {
	if err := change(); err != nil {
		return err
	}
	if err := uc.Imports.Update(store, *imp); err != nil {
		return err
	}
	uc.Hub.Publish(progressOf(*imp))
	return nil
}

func (uc ProcessInvoiceImport) fail(store context.Context, imp *entity.InvoiceImport, reason string) {
	if !imp.Status.InProgress() {
		// Conclude succeeded in memory but the save failed: reload to know the real status.
		saved, err := uc.Imports.FindByID(store, imp.UserID, imp.ID)
		if err != nil || !saved.Status.InProgress() {
			return
		}
		*imp = saved
	}
	if err := imp.Fail(reason); err != nil {
		return
	}
	if err := uc.Imports.Update(store, *imp); err != nil {
		slog.ErrorContext(store, "saving a failed invoice import", "import", imp.ID.String(), "error", err)
	}
	uc.Hub.Publish(progressOf(*imp))
}

// reason turns an error into the message the user sees. Internal errors are logged and
// replaced by a generic message, so no SQL or file path leaks.
func (uc ProcessInvoiceImport) reason(ctx context.Context, imp entity.InvoiceImport, err error) string {
	switch {
	case ctx.Err() != nil:
		return InterruptedReason
	case errors.Is(err, domainerr.ErrValidation):
		return userMessage(err)
	case errors.Is(err, domainerr.ErrNotFound):
		return "the bank account was deleted while the invoice was being processed"
	default:
		slog.ErrorContext(ctx, "invoice import failed", "import", imp.ID.String(), "status", string(imp.Status), "error", err)
		return "internal error while processing the invoice"
	}
}
