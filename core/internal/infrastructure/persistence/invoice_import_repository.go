package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// invoiceImportModel maps the invoice_imports table. Rows is only used to preload them.
type invoiceImportModel struct {
	ID                  uuidValue `gorm:"type:uuid;primaryKey"`
	UserID              uuidValue `gorm:"type:uuid"`
	BankAccountID       uuidValue `gorm:"type:uuid"`
	FileName            string
	Status              string
	RequestedCompetence *time.Time `gorm:"type:date"`
	Competence          *time.Time `gorm:"type:date"`
	Error               *string
	UploadedAt          time.Time
	AuditModel

	Rows []invoiceImportRowModel `gorm:"foreignKey:ImportID"`
}

func (invoiceImportModel) TableName() string { return "invoice_imports" }

// invoiceImportRowModel maps the invoice_import_rows table.
type invoiceImportRowModel struct {
	ID                uuidValue `gorm:"type:uuid;primaryKey"`
	ImportID          uuidValue `gorm:"type:uuid"`
	Position          int
	Match             string
	Date              time.Time `gorm:"type:date"`
	AmountCents       int64
	Description       string
	CardDigits        *string
	InstallmentNumber *int
	InstallmentTotal  *int
	Kind              string
	CardID            *uuidValue `gorm:"type:uuid"`
	MatchedExpenseID  *uuidValue `gorm:"type:uuid"`
	// MatchedRecurringExpenseID is set instead of MatchedExpenseID on subscription rows.
	MatchedRecurringExpenseID *uuidValue `gorm:"type:uuid"`
	AuditModel
}

func (invoiceImportRowModel) TableName() string { return "invoice_import_rows" }

func newInvoiceImportModel(imp entity.InvoiceImport) invoiceImportModel {
	m := invoiceImportModel{
		ID:                  imp.ID.Value,
		UserID:              imp.UserID.Value,
		BankAccountID:       imp.BankAccountID.Value,
		FileName:            imp.FileName,
		Status:              string(imp.Status),
		RequestedCompetence: firstDayPtr(imp.RequestedCompetence),
		Competence:          firstDayPtr(imp.Competence),
		UploadedAt:          imp.UploadedAt,
	}
	if imp.Error != "" {
		m.Error = &imp.Error
	}
	return m
}

func newInvoiceImportRowModels(imp entity.InvoiceImport) ([]invoiceImportRowModel, error) {
	rows := make([]invoiceImportRowModel, len(imp.Rows))
	for i, r := range imp.Rows {
		id, err := valueobject.GenerateID()
		if err != nil {
			return nil, err
		}
		m := invoiceImportRowModel{
			ID:                        id.Value,
			ImportID:                  imp.ID.Value,
			Position:                  r.Position,
			Match:                     string(r.Match),
			Date:                      r.Line.Date,
			AmountCents:               r.Line.Amount.Cents,
			Description:               r.Line.Description,
			Kind:                      string(r.Line.Kind),
			CardID:                    uuidPtr(r.CardID),
			MatchedExpenseID:          uuidPtr(r.MatchedExpenseID),
			MatchedRecurringExpenseID: uuidPtr(r.MatchedRecurringExpenseID),
		}
		if d := r.Line.CardDigits; d != "" {
			m.CardDigits = &d
		}
		if in := r.Line.Installment; in != nil {
			n, t := in.Number, in.Total
			m.InstallmentNumber, m.InstallmentTotal = &n, &t
		}
		rows[i] = m
	}
	return rows, nil
}

func (m invoiceImportModel) toEntity(bankCode string) entity.InvoiceImport {
	imp := entity.InvoiceImport{
		ID:                  valueobject.IDFromUUID(m.ID),
		UserID:              valueobject.IDFromUUID(m.UserID),
		BankAccountID:       valueobject.IDFromUUID(m.BankAccountID),
		FileName:            m.FileName,
		Status:              valueobject.ImportStatus(m.Status),
		RequestedCompetence: yearMonthPtr(m.RequestedCompetence),
		Competence:          yearMonthPtr(m.Competence),
		UploadedAt:          m.UploadedAt.UTC(),
	}
	if m.Error != nil {
		imp.Error = *m.Error
	}
	if len(m.Rows) > 0 {
		imp.Rows = make([]entity.InvoiceRow, len(m.Rows))
	}
	for i, r := range m.Rows {
		line := valueobject.InvoiceLine{
			Bank:        bankCode,
			Date:        valueobject.DateOf(r.Date),
			Amount:      valueobject.NewMoney(r.AmountCents),
			Description: r.Description,
			Kind:        valueobject.ExpenseKind(r.Kind),
		}
		if r.CardDigits != nil {
			line.CardDigits = *r.CardDigits
		}
		if r.InstallmentNumber != nil && r.InstallmentTotal != nil {
			line.Installment = &valueobject.InstallmentRef{Number: *r.InstallmentNumber, Total: *r.InstallmentTotal}
		}
		imp.Rows[i] = entity.InvoiceRow{
			Position:                  r.Position,
			Line:                      line,
			Match:                     valueobject.MatchStatus(r.Match),
			CardID:                    idPtr(r.CardID),
			MatchedExpenseID:          idPtr(r.MatchedExpenseID),
			MatchedRecurringExpenseID: idPtr(r.MatchedRecurringExpenseID),
		}
	}
	return imp
}

// InvoiceImportRepository implements repository.IInvoiceImportRepository.
type InvoiceImportRepository struct {
	DB *gorm.DB
}

const invoiceImportResource = "invoice import"

// Create implements repository.IInvoiceImportRepository.
func (r InvoiceImportRepository) Create(ctx context.Context, imp entity.InvoiceImport) error {
	m := newInvoiceImportModel(imp)
	return conn(ctx, r.DB).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(&m).Error; err != nil {
			return mapError(err, invoiceImportResource, "invoice import already exists")
		}
		return insertRows(tx, imp)
	})
}

// FindByID implements repository.IInvoiceImportRepository.
func (r InvoiceImportRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (entity.InvoiceImport, error) {
	var m invoiceImportModel
	err := conn(ctx, r.DB).
		Preload("Rows", func(db *gorm.DB) *gorm.DB { return db.Order("position") }).
		First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error
	if err != nil {
		return entity.InvoiceImport{}, mapError(err, invoiceImportResource, "")
	}
	bankCode, err := r.bankCode(ctx, m.BankAccountID)
	if err != nil {
		return entity.InvoiceImport{}, err
	}
	return m.toEntity(bankCode), nil
}

// ListByUser implements repository.IInvoiceImportRepository.
func (r InvoiceImportRepository) ListByUser(ctx context.Context, userID valueobject.ID, page repository.Page) (repository.Paged[entity.InvoiceImport], error) {
	var models []invoiceImportModel
	q := conn(ctx, r.DB).Where("user_id = ?", userID.Value)
	total, err := findPage(q, "uploaded_at DESC, id DESC", page, nil, &models)
	return mapPaged(models, total, func(m invoiceImportModel) entity.InvoiceImport { return m.toEntity("") }), err
}

// Update implements repository.IInvoiceImportRepository. The row only changes when its
// stored status can move to the new one, so two concurrent changes (e.g. two
// confirmations) can't both succeed: the second one gets ErrConflict. The status and the
// rows are saved in one transaction (joining the caller's), so a failed insert leaves the
// status as it was, and an import erased in the meantime (soft-deleted, so it matches no
// row) never gets rows written back.
func (r InvoiceImportRepository) Update(ctx context.Context, imp entity.InvoiceImport) error {
	m := newInvoiceImportModel(imp)
	return conn(ctx, r.DB).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&invoiceImportModel{}).
			Where("id = ? AND user_id = ? AND status IN ?", imp.ID.Value, imp.UserID.Value, statusNames(imp.Status.Predecessors())).
			Updates(map[string]any{"status": m.Status, "competence": m.Competence, "error": m.Error})
		if res.Error != nil {
			return mapError(res.Error, invoiceImportResource, "")
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("%w: the invoice import changed in the meantime", domainerr.ErrConflict)
		}
		return insertRows(tx, imp)
	})
}

// FailInterrupted implements repository.IInvoiceImportRepository.
func (r InvoiceImportRepository) FailInterrupted(ctx context.Context, reason string) (int64, error) {
	res := conn(ctx, r.DB).Model(&invoiceImportModel{}).
		Where("status IN ?", statusNames(valueobject.ImportFailed.Predecessors())).
		Updates(map[string]any{"status": string(valueobject.ImportFailed), "error": reason})
	return res.RowsAffected, res.Error
}

// insertRows stores the preview rows the first time the import has them, in the
// transaction db.
func insertRows(db *gorm.DB, imp entity.InvoiceImport) error {
	if len(imp.Rows) == 0 {
		return nil
	}
	var stored int64
	if err := db.Model(&invoiceImportRowModel{}).Where("import_id = ?", imp.ID.Value).Count(&stored).Error; err != nil {
		return err
	}
	if stored > 0 {
		return nil
	}
	rows, err := newInvoiceImportRowModels(imp)
	if err != nil {
		return err
	}
	return mapError(db.CreateInBatches(&rows, 200).Error, "invoice import row", "invoice import row already exists")
}

func (r InvoiceImportRepository) bankCode(ctx context.Context, accountID uuidValue) (string, error) {
	var code string
	err := conn(ctx, r.DB).Unscoped().Model(&bankAccountModel{}).Select("bank_code").
		Where("id = ?", accountID).Scan(&code).Error
	return code, err
}

func statusNames(statuses []valueobject.ImportStatus) []string {
	out := make([]string, len(statuses))
	for i, s := range statuses {
		out[i] = string(s)
	}
	return out
}

func firstDayPtr(ym *valueobject.YearMonth) *time.Time {
	if ym == nil {
		return nil
	}
	d := ym.FirstDay()
	return &d
}

func yearMonthPtr(t *time.Time) *valueobject.YearMonth {
	if t == nil {
		return nil
	}
	ym := valueobject.NewYearMonthFromDate(*t)
	return &ym
}
