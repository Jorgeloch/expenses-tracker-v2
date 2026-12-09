// Package faturas adapts the Python invoice parser (scripts/faturas) to the
// application.InvoiceParser port.
package faturas

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Columns is the header of the CSV the parser writes.
var Columns = []string{"bank", "date", "value", "description", "card", "installments", "type"}

// kinds maps the CSV `type` column to the expense kinds. Payments of the previous invoice
// never reach the CSV.
var kinds = map[string]valueobject.ExpenseKind{
	"compra":  valueobject.Purchase,
	"encargo": valueobject.Fee,
	"estorno": valueobject.Refund,
}

// ReadCSV reads the parser's output into invoice lines. A malformed file is an internal
// error (the two sides disagree on the format), not the user's fault.
func ReadCSV(r io.Reader) ([]valueobject.InvoiceLine, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(Columns)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("reading the parser CSV header: %w", err)
	}
	if !slices.Equal(header, Columns) {
		return nil, fmt.Errorf("unexpected parser CSV header %v, want %v", header, Columns)
	}

	var lines []valueobject.InvoiceLine
	for n := 2; ; n++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return lines, nil
		}
		if err != nil {
			return nil, fmt.Errorf("parser CSV: %w", err)
		}
		line, err := parseRecord(rec)
		if err != nil {
			return nil, fmt.Errorf("parser CSV line %d: %w", n, err)
		}
		lines = append(lines, line)
	}
}

func parseRecord(rec []string) (valueobject.InvoiceLine, error) {
	date, err := valueobject.ParseDate(rec[1])
	if err != nil {
		return valueobject.InvoiceLine{}, err
	}
	amount, err := valueobject.ParseMoney(rec[2])
	if err != nil {
		return valueobject.InvoiceLine{}, err
	}
	kind, ok := kinds[rec[6]]
	if !ok {
		return valueobject.InvoiceLine{}, fmt.Errorf("unknown type %q", rec[6])
	}
	installment, err := parseInstallment(rec[5])
	if err != nil {
		return valueobject.InvoiceLine{}, err
	}
	return valueobject.NewInvoiceLine(valueobject.InvoiceLine{
		Bank:        rec[0],
		Date:        date,
		Amount:      amount,
		Description: rec[3],
		CardDigits:  rec[4],
		Installment: installment,
		Kind:        kind,
	})
}

// parseInstallment reads "k/N"; empty means none.
func parseInstallment(s string) (*valueobject.InstallmentRef, error) {
	if s == "" {
		return nil, nil
	}
	num, total, ok := strings.Cut(s, "/")
	n, err1 := strconv.Atoi(num)
	t, err2 := strconv.Atoi(total)
	if !ok || err1 != nil || err2 != nil {
		return nil, fmt.Errorf("invalid installments %q", s)
	}
	return &valueobject.InstallmentRef{Number: n, Total: t}, nil
}
