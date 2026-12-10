package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// ReceivableLineDTO is one amount behind a person's receivable: a part they owe
// (`DUE`/`UPCOMING`) or a repayment (`RECEIVED`/`EXPECTED`).
type ReceivableLineDTO struct {
	Kind   string `json:"kind" enums:"INCOME,RECURRING_INCOME,CASH_EXPENSE,INSTALLMENT,RECURRING_EXPENSE" example:"INSTALLMENT"`
	Status string `json:"status" enums:"DUE,UPCOMING,RECEIVED,EXPECTED" example:"DUE"`
	// Date is the income or occurrence date, or the purchase date of an installment.
	Date string `json:"date" format:"date" example:"2026-11-20"`
	// Month is the bill month for items on a bill, the month of the date otherwise.
	Month       string `json:"month" example:"2026-12"`
	Description string `json:"description" example:"Phone"`
	// ItemAmount is the full installment, occurrence or income amount (positive).
	ItemAmount string `json:"itemAmount" example:"236.84"`
	// Amount is the person's part: what they owe (negative for refunds) or the repayment
	// credited to them.
	Amount string `json:"amount" example:"118.42"`
	// Share is the share used; omitted when the person owes the whole amount, and on repayments.
	Share *appdto.ShareDTO `json:"share,omitempty"`
	// SourceID is the expense, income or recurring expense segment the line comes from.
	SourceID string `json:"sourceId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c03"`
	// SeriesID is set on recurring lines.
	SeriesID    *string `json:"seriesId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c03"`
	Installment *string `json:"installment,omitempty" example:"1/3"`
	Overridden  bool    `json:"overridden" example:"false"`
	Refund      bool    `json:"refund" example:"false"`
} //@name ReceivableLine
