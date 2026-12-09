package valueobject_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestNormalizeText(t *testing.T) {
	tests := []struct{ in, want string }{
		{"DL *UberRides", "dluberrides"},
		{"dl*uberrides", "dluberrides"},
		{"DL Uber Rides", "dluberrides"},
		{"Pão de Açúcar", "paodeacucar"},
		{"Ñandú Çá", "nanduca"},
		{"Loja 123", "loja123"},
		{"", ""},
		{" *-. ", ""},
	}
	for _, tt := range tests {
		if got := valueobject.NormalizeText(tt.in); got != tt.want {
			t.Errorf("NormalizeText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
