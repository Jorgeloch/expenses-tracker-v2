package entity

import (
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

const (
	// MaxDescriptionLength caps descriptions of expenses and incomes.
	MaxDescriptionLength = 200
	// MaxInstallments caps the number of installments of a credit expense.
	MaxInstallments = 72
)

// Expense is a one-off expense.
//
// Amount is the total, always positive; a REFUND counts negatively in totals. CREDIT
// expenses belong to a BankAccount (whose bill they go to), optionally to one of its cards
// (some invoice rows have no card, e.g. interest or Pix on credit), and are split into
// InstallmentCount installments. CASH expenses have neither.
type Expense struct {
	ID               valueobject.ID
	UserID           valueobject.ID
	Description      string
	Amount           valueobject.Money
	Method           valueobject.PaymentMethod
	Kind             valueobject.ExpenseKind
	Source           valueobject.ExpenseSource
	Date             time.Time
	BankAccountID    *valueobject.ID
	CardID           *valueobject.ID
	InstallmentCount int
	// SourceImportID is the invoice import that created the expense (Source INVOICE).
	SourceImportID *valueobject.ID
}

// ExpenseDetails are the fields every expense has.
type ExpenseDetails struct {
	Description string
	Amount      valueobject.Money
	Kind        valueobject.ExpenseKind
	Source      valueobject.ExpenseSource
	Date        time.Time
}

// NewCashExpense builds an expense paid at once (cash, debit, Pix).
func NewCashExpense(userID valueobject.ID, d ExpenseDetails) (Expense, error) {
	return newExpense(userID, d, valueobject.Cash, nil, nil, 0)
}

// NewCreditExpense builds an expense charged to the account's bill in installments. card
// is optional; when given it must belong to the account. A refund can't have installments.
func NewCreditExpense(account BankAccount, card *Card, d ExpenseDetails, installments int) (Expense, error) {
	if account.ID.IsZero() {
		return Expense{}, domainerr.Validation("a credit expense needs a bank account")
	}
	var cardID *valueobject.ID
	if card != nil {
		if card.BankAccountID != account.ID {
			return Expense{}, domainerr.Validation("card %s doesn't belong to the bank account", card.LastDigits)
		}
		cardID = &card.ID
	}
	if installments < 1 || installments > MaxInstallments {
		return Expense{}, domainerr.Validation("installments must be between 1 and %d", MaxInstallments)
	}
	if d.Kind == valueobject.Refund && installments != 1 {
		return Expense{}, domainerr.Validation("a refund can't have installments")
	}
	accountID := account.ID
	return newExpense(account.UserID, d, valueobject.Credit, &accountID, cardID, installments)
}

// SignedAmount is the amount as it affects the balance: positive for purchases and fees,
// negative for refunds.
func (e Expense) SignedAmount() valueobject.Money {
	if e.Kind == valueobject.Refund {
		return e.Amount.Neg()
	}
	return e.Amount
}

func newExpense(userID valueobject.ID, d ExpenseDetails, method valueobject.PaymentMethod, accountID, cardID *valueobject.ID, installments int) (Expense, error) {
	e := Expense{
		UserID:           userID,
		Description:      strings.TrimSpace(d.Description),
		Amount:           d.Amount,
		Method:           method,
		Kind:             d.Kind,
		Source:           d.Source,
		Date:             valueobject.DateOf(d.Date),
		BankAccountID:    accountID,
		CardID:           cardID,
		InstallmentCount: installments,
	}
	if e.Kind == "" {
		e.Kind = valueobject.Purchase
	}
	if e.Source == "" {
		e.Source = valueobject.SourceManual
	}
	if err := e.validate(); err != nil {
		return Expense{}, err
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return Expense{}, err
	}
	e.ID = id
	return e, nil
}

func (e Expense) validate() error {
	if e.UserID.IsZero() {
		return domainerr.Validation("expense owner must be provided")
	}
	if err := validateDescription(e.Description); err != nil {
		return err
	}
	if !e.Amount.IsPositive() {
		return domainerr.Validation("amount must be greater than zero")
	}
	if _, err := valueobject.ParseExpenseKind(string(e.Kind)); err != nil {
		return err
	}
	if d := e.Date; d.IsZero() {
		return domainerr.Validation("date must be provided")
	}
	return nil
}

func validateDescription(description string) error {
	if description == "" {
		return domainerr.Validation("description must be provided")
	}
	if len([]rune(description)) > MaxDescriptionLength {
		return domainerr.Validation("description must have at most %d characters", MaxDescriptionLength)
	}
	return nil
}
