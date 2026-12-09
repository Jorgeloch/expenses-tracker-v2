package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ExpenseDTO is a one-off expense. `amount` is the total, always positive; a REFUND counts
// negatively. Credit expenses have a bank account, an optional card and their installments.
type ExpenseDTO struct {
	ID            string  `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c03"`
	Description   string  `json:"description" example:"Notebook"`
	Amount        string  `json:"amount" example:"100.00"`
	Method        string  `json:"method" enums:"CASH,CREDIT" example:"CREDIT"`
	Kind          string  `json:"kind" enums:"PURCHASE,FEE,REFUND" example:"PURCHASE"`
	Source        string  `json:"source" enums:"MANUAL,INVOICE" example:"MANUAL"`
	Date          string  `json:"date" format:"date" example:"2026-11-20"`
	BankAccountID *string `json:"bankAccountId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID        *string `json:"cardId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	// SourceImportID is the invoice import that added the expense (source INVOICE).
	SourceImportID *string          `json:"sourceImportId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c10"`
	Installments   []InstallmentDTO `json:"installments"`
	// Tags are the expense's tags, by name; always present, possibly empty.
	Tags []appdto.ItemTagDTO `json:"tags"`
} //@name Expense
