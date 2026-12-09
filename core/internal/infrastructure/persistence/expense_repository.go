package persistence

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// expenseModel maps the expenses table. Installments is only used to preload them.
type expenseModel struct {
	ID               uuidValue `gorm:"type:uuid;primaryKey"`
	UserID           uuidValue `gorm:"type:uuid"`
	Description      string
	AmountCents      int64
	Method           string
	Kind             string
	Source           string
	Date             time.Time  `gorm:"type:date"`
	BankAccountID    *uuidValue `gorm:"type:uuid"`
	CardID           *uuidValue `gorm:"type:uuid"`
	InstallmentCount int
	SourceImportID   *uuidValue `gorm:"type:uuid"`
	AuditModel

	Installments []installmentModel `gorm:"foreignKey:ExpenseID"`
}

func (expenseModel) TableName() string { return "expenses" }

// installmentModel maps the installments table.
type installmentModel struct {
	ID          uuidValue `gorm:"type:uuid;primaryKey"`
	ExpenseID   uuidValue `gorm:"type:uuid"`
	Number      int
	Total       int
	AmountCents int64
	Competence  time.Time `gorm:"type:date"`
	AuditModel
}

func (installmentModel) TableName() string { return "installments" }

func newExpenseModel(e entity.Expense) expenseModel {
	return expenseModel{
		ID:               e.ID.Value,
		UserID:           e.UserID.Value,
		Description:      e.Description,
		AmountCents:      e.Amount.Cents,
		Method:           string(e.Method),
		Kind:             string(e.Kind),
		Source:           string(e.Source),
		Date:             e.Date,
		BankAccountID:    uuidPtr(e.BankAccountID),
		CardID:           uuidPtr(e.CardID),
		InstallmentCount: e.InstallmentCount,
		SourceImportID:   uuidPtr(e.SourceImportID),
	}
}

func (m expenseModel) toEntity() repository.ExpenseWithInstallments {
	out := repository.ExpenseWithInstallments{
		Expense: entity.Expense{
			ID:               valueobject.IDFromUUID(m.ID),
			UserID:           valueobject.IDFromUUID(m.UserID),
			Description:      m.Description,
			Amount:           valueobject.NewMoney(m.AmountCents),
			Method:           valueobject.PaymentMethod(m.Method),
			Kind:             valueobject.ExpenseKind(m.Kind),
			Source:           valueobject.ExpenseSource(m.Source),
			Date:             valueobject.DateOf(m.Date),
			BankAccountID:    idPtr(m.BankAccountID),
			CardID:           idPtr(m.CardID),
			InstallmentCount: m.InstallmentCount,
			SourceImportID:   idPtr(m.SourceImportID),
		},
		Installments: make([]entity.Installment, len(m.Installments)),
	}
	for i, in := range m.Installments {
		out.Installments[i] = entity.Installment{
			ID:         valueobject.IDFromUUID(in.ID),
			ExpenseID:  valueobject.IDFromUUID(in.ExpenseID),
			Number:     in.Number,
			Total:      in.Total,
			Amount:     valueobject.NewMoney(in.AmountCents),
			Competence: valueobject.NewYearMonthFromDate(in.Competence),
		}
	}
	return out
}

// ExpenseRepository implements repository.IExpenseRepository.
type ExpenseRepository struct {
	DB *gorm.DB
}

const expenseResource = "expense"

// Create implements repository.IExpenseRepository.
func (r ExpenseRepository) Create(ctx context.Context, e entity.Expense, installments []entity.Installment) error {
	db := conn(ctx, r.DB)
	m := newExpenseModel(e)
	if err := db.Omit(clause.Associations).Create(&m).Error; err != nil {
		return mapError(err, expenseResource, "expense already exists")
	}
	if len(installments) == 0 {
		return nil
	}
	rows := make([]installmentModel, len(installments))
	for i, in := range installments {
		rows[i] = installmentModel{
			ID:          in.ID.Value,
			ExpenseID:   in.ExpenseID.Value,
			Number:      in.Number,
			Total:       in.Total,
			AmountCents: in.Amount.Cents,
			Competence:  in.Competence.FirstDay(),
		}
	}
	return mapError(db.Create(&rows).Error, "installment", "installment already exists")
}

// FindByID implements repository.IExpenseRepository.
func (r ExpenseRepository) FindByID(ctx context.Context, userID, id valueobject.ID) (repository.ExpenseWithInstallments, error) {
	var m expenseModel
	err := r.withInstallments(ctx).First(&m, "id = ? AND user_id = ?", id.Value, userID.Value).Error
	if err != nil {
		return repository.ExpenseWithInstallments{}, mapError(err, expenseResource, "")
	}
	return m.toEntity(), nil
}

// ListByUser implements repository.IExpenseRepository.
func (r ExpenseRepository) ListByUser(ctx context.Context, userID valueobject.ID, f repository.ExpenseFilter, page repository.Page) (repository.Paged[repository.ExpenseWithInstallments], error) {
	q := conn(ctx, r.DB).Where("user_id = ?", userID.Value)
	if f.From != nil {
		q = q.Where("date >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("date <= ?", *f.To)
	}
	if f.BankAccountID != nil {
		q = q.Where("bank_account_id = ?", f.BankAccountID.Value)
	}
	if f.Tags != nil {
		tagged, err := itemsWithTags(q, userID, valueobject.TaggedExpense, *f.Tags)
		if err != nil {
			return repository.Paged[repository.ExpenseWithInstallments]{}, err
		}
		q = q.Where("id IN (?)", tagged)
	}
	var models []expenseModel
	total, err := findPage(q, "date DESC, id DESC", page, preloadInstallments, &models)
	return mapPaged(models, total, expenseModel.toEntity), err
}

// SoftDelete implements repository.IExpenseRepository.
func (r ExpenseRepository) SoftDelete(ctx context.Context, userID, id valueobject.ID) error {
	n, err := SoftDelete(ctx, r.DB, &expenseModel{}, "id = ? AND user_id = ?", id.Value, userID.Value)
	if err := expectOne(n, err, expenseResource); err != nil {
		return err
	}
	_, err = SoftDelete(ctx, r.DB, &installmentModel{}, "expense_id = ?", id.Value)
	return err
}

// ListByBills implements repository.IExpenseRepository.
func (r ExpenseRepository) ListByBills(ctx context.Context, userID, bankAccountID valueobject.ID, from, to valueobject.YearMonth) ([]repository.ExpenseWithInstallments, error) {
	onBills := conn(ctx, r.DB).Model(&installmentModel{}).Select("expense_id").
		Where("competence BETWEEN ? AND ?", from.FirstDay(), to.FirstDay())
	var models []expenseModel
	err := r.withInstallments(ctx).
		Where("user_id = ? AND bank_account_id = ? AND id IN (?)", userID.Value, bankAccountID.Value, onBills).
		Order("date, id").Find(&models).Error
	if err != nil {
		return nil, err
	}
	out := make([]repository.ExpenseWithInstallments, len(models))
	for i, m := range models {
		out[i] = m.toEntity()
	}
	return out, nil
}

// CountByBankAccount implements repository.IExpenseRepository.
func (r ExpenseRepository) CountByBankAccount(ctx context.Context, userID, bankAccountID valueobject.ID) (int64, error) {
	var n int64
	err := conn(ctx, r.DB).Model(&expenseModel{}).
		Where("user_id = ? AND bank_account_id = ?", userID.Value, bankAccountID.Value).Count(&n).Error
	return n, err
}

func (r ExpenseRepository) withInstallments(ctx context.Context) *gorm.DB {
	return preloadInstallments(conn(ctx, r.DB))
}

// preloadInstallments loads each expense's installments, ordered by number.
func preloadInstallments(q *gorm.DB) *gorm.DB {
	return q.Preload("Installments", func(db *gorm.DB) *gorm.DB { return db.Order("number") })
}
