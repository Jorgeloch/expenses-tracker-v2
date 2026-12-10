package valueobject_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestNewDescriptionCondition(t *testing.T) {
	for _, op := range []string{"CONTAINS", "STARTS_WITH", "EQUALS"} {
		if c, err := valueobject.NewDescriptionCondition(op, "Uber"); err != nil || string(c.Op) != op {
			t.Errorf("op %s: %+v, %v", op, c, err)
		}
	}
	c, err := valueobject.NewDescriptionCondition("CONTAINS", "  Pão Doce ")
	if err != nil || c.Value != "Pão Doce" || c.Normalized != "paodoce" {
		t.Errorf("value should be trimmed and normalized, got %+v, %v", c, err)
	}
	if _, err := valueobject.NewDescriptionCondition("CONTAINS", strings.Repeat("a", 100)); err != nil {
		t.Errorf("100 chars should be valid: %v", err)
	}
	for name, in := range map[string][2]string{
		"bad op":      {"LIKE", "x"},
		"too long":    {"CONTAINS", strings.Repeat("a", 101)},
		"punctuation": {"CONTAINS", " *-. "},
		"empty":       {"CONTAINS", ""},
	} {
		if _, err := valueobject.NewDescriptionCondition(in[0], in[1]); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s should be a validation error, got %v", name, err)
		}
	}
}

func TestDescriptionConditionMatches(t *testing.T) {
	tests := []struct {
		op, value, description string
		want                   bool
	}{
		{"CONTAINS", "uber", "DL *UberRides", true},
		{"CONTAINS", "ifood", "DL *UberRides", false},
		{"STARTS_WITH", "dl uber", "DL *UberRides", true},
		{"STARTS_WITH", "rides", "DL *UberRides", false},
		{"EQUALS", "dluberrides", "DL *UberRides", true},
		{"EQUALS", "uber", "DL *UberRides", false},
		{"CONTAINS", "acucar", "Pão de Açúcar", true},
	}
	for _, tt := range tests {
		c, err := valueobject.NewDescriptionCondition(tt.op, tt.value)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Matches(tt.description); got != tt.want {
			t.Errorf("%s %q matches %q = %v, want %v", tt.op, tt.value, tt.description, got, tt.want)
		}
	}
}
