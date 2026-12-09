package valueobject_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestParseMoney(t *testing.T) {
	tests := []struct {
		in    string
		cents int64
		ok    bool
	}{
		{"98.16", 9816, true},
		{"98.1", 9810, true},
		{"1234", 123400, true},
		{"0.05", 5, true},
		{"-3.50", -350, true},
		{"+7", 700, true},
		{" 12.30 ", 1230, true},
		{"", 0, false},
		{"1.234", 0, false},
		{"1,50", 0, false},
		{"abc", 0, false},
		{".50", 0, false},
		{"10.", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := valueobject.ParseMoney(tt.in)
			if tt.ok != (err == nil) {
				t.Fatalf("ParseMoney(%q) error = %v, want ok=%v", tt.in, err, tt.ok)
			}
			if err != nil && !errors.Is(err, domainerr.ErrValidation) {
				t.Errorf("error should wrap ErrValidation, got %v", err)
			}
			if tt.ok && got.Cents != tt.cents {
				t.Errorf("ParseMoney(%q) = %d cents, want %d", tt.in, got.Cents, tt.cents)
			}
		})
	}
}

func TestMoneyString(t *testing.T) {
	for cents, want := range map[int64]string{0: "0.00", 5: "0.05", 9816: "98.16", -5: "-0.05", -123456: "-1234.56"} {
		if got := valueobject.NewMoney(cents).String(); got != want {
			t.Errorf("NewMoney(%d).String() = %q, want %q", cents, got, want)
		}
	}
}

func TestMoneySplit(t *testing.T) {
	tests := []struct {
		cents int64
		n     int
		want  []int64
	}{
		{10000, 3, []int64{3334, 3333, 3333}},
		{10001, 3, []int64{3334, 3334, 3333}},
		{9900, 3, []int64{3300, 3300, 3300}},
		{5, 1, []int64{5}},
		{2, 4, []int64{1, 1, 0, 0}},
		{-10000, 3, []int64{-3334, -3333, -3333}},
	}
	for _, tt := range tests {
		parts, err := valueobject.NewMoney(tt.cents).Split(tt.n)
		if err != nil {
			t.Fatalf("Split(%d, %d): %v", tt.cents, tt.n, err)
		}
		var sum int64
		for i, p := range parts {
			sum += p.Cents
			if p.Cents != tt.want[i] {
				t.Errorf("Split(%d, %d)[%d] = %d, want %d", tt.cents, tt.n, i, p.Cents, tt.want[i])
			}
		}
		if sum != tt.cents {
			t.Errorf("Split(%d, %d) adds up to %d", tt.cents, tt.n, sum)
		}
	}

	if _, err := valueobject.NewMoney(100).Split(0); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("Split(0) should be a validation error, got %v", err)
	}
}

func TestMoneyArithmetic(t *testing.T) {
	a, b := valueobject.NewMoney(1000), valueobject.NewMoney(250)
	if got := a.Sub(b).Add(b.Neg()).MulInt(2); got.Cents != 1000 {
		t.Errorf("(1000-250-250)*2 = %d, want 1000", got.Cents)
	}
	if !valueobject.NewMoney(-1).IsNegative() || !valueobject.NewMoney(1).IsPositive() || !valueobject.NewMoney(0).IsZero() {
		t.Error("sign helpers are wrong")
	}
}
