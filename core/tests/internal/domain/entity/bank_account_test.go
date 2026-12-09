package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func TestInvoiceCompetence(t *testing.T) {
	tests := []struct {
		name         string
		closing, due int
		purchase     time.Time
		want         string
	}{
		// Nubank-like: closes on the 1st, due on the 9th of the same month.
		{"nubank, mid month", 1, 9, date(2026, 10, 5), "2026-11"},
		{"nubank, on closing day", 1, 9, date(2026, 11, 1), "2026-12"},
		// Inter-like: closes on the 8th, due on the 15th.
		{"inter, day before closing", 8, 15, date(2026, 11, 7), "2026-11"},
		{"inter, on closing day", 8, 15, date(2026, 11, 8), "2026-12"},
		// Due day before closing day: the bill is due the month after it closes.
		{"due next month", 25, 5, date(2026, 11, 20), "2026-12"},
		{"due next month, year turn", 25, 5, date(2026, 12, 26), "2027-02"},
		{"december closing goes to january", 1, 9, date(2026, 12, 3), "2027-01"},
		// Closing day 31 in a 28-day month closes on the 28th.
		{"closing clamped to february", 31, 10, date(2026, 2, 28), "2026-04"},
		{"before clamped closing", 31, 10, date(2026, 2, 27), "2026-03"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newAccount(t, tt.closing, tt.due)
			if got := a.InvoiceCompetence(tt.purchase).String(); got != tt.want {
				t.Errorf("InvoiceCompetence(%s) = %s, want %s", tt.purchase.Format("2006-01-02"), got, tt.want)
			}
		})
	}
}

func TestNewBankAccountValidation(t *testing.T) {
	user := newID(t)
	long := string(make([]rune, entity.MaxNicknameLength+1))
	for name, build := range map[string]func() error{
		"no bank":       func() error { _, err := entity.NewBankAccount(user, " ", "", 1, 9); return err },
		"closing day 0": func() error { _, err := entity.NewBankAccount(user, "nubank", "", 0, 9); return err },
		"due day 32":    func() error { _, err := entity.NewBankAccount(user, "nubank", "", 1, 32); return err },
		"long nickname": func() error { _, err := entity.NewBankAccount(user, "nubank", long, 1, 9); return err },
	} {
		if err := build(); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}

func TestBankAccountChange(t *testing.T) {
	a := newAccount(t, 1, 9)
	nick, closing, bad := " PJ ", 3, 40
	if err := a.Change(entity.BankAccountChanges{Nickname: &nick, ClosingDay: &closing}); err != nil {
		t.Fatalf("Change: %v", err)
	}
	if a.Nickname != "PJ" || a.ClosingDay != 3 || a.DueDay != 9 {
		t.Errorf("unexpected account %+v", a)
	}
	if err := a.Change(entity.BankAccountChanges{DueDay: &bad, Nickname: &nick}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("want validation error, got %v", err)
	}
	if a.DueDay != 9 {
		t.Error("a failed change must leave the account untouched")
	}
}
