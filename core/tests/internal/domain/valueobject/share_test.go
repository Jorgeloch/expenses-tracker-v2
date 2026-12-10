package valueobject_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func str(s string) *string { return &s }

func TestPercentShare(t *testing.T) {
	for _, bps := range []int{1, 5000, 10000} {
		if s, err := valueobject.PercentShare(bps); err != nil || s.Bps != bps || !s.IsPercent() {
			t.Errorf("PercentShare(%d) = %+v, %v", bps, s, err)
		}
	}
	for _, bps := range []int{0, -1, 10001} {
		if _, err := valueobject.PercentShare(bps); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("PercentShare(%d) should be a validation error, got %v", bps, err)
		}
	}
}

func TestAmountShare(t *testing.T) {
	if s, err := valueobject.AmountShare(valueobject.NewMoney(4000)); err != nil || s.IsPercent() || s.Amount.Cents != 4000 {
		t.Errorf("AmountShare(40.00) = %+v, %v", s, err)
	}
	for _, c := range []int64{0, -1} {
		if _, err := valueobject.AmountShare(valueobject.NewMoney(c)); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("AmountShare(%d) should be a validation error, got %v", c, err)
		}
	}
}

func TestParseShare(t *testing.T) {
	for in, bps := range map[string]int{"50": 5000, "33.33": 3333, "0.01": 1, "100": 10000} {
		s, err := valueobject.ParseShare(str(in), nil)
		if err != nil || s == nil || s.Bps != bps {
			t.Errorf("ParseShare(percent %q) = %+v, %v; want %d bps", in, s, err, bps)
		}
	}
	for _, in := range []string{"100.01", "0", "-5", "1.234", "abc", ""} {
		if _, err := valueobject.ParseShare(str(in), nil); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("ParseShare(percent %q) should be a validation error, got %v", in, err)
		}
	}
	if s, err := valueobject.ParseShare(nil, str("40.00")); err != nil || s == nil || s.Amount.Cents != 4000 {
		t.Errorf("ParseShare(amount 40.00) = %+v, %v", s, err)
	}
	for _, in := range []string{"0", "-1", "x"} {
		if _, err := valueobject.ParseShare(nil, str(in)); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("ParseShare(amount %q) should be a validation error, got %v", in, err)
		}
	}
	if _, err := valueobject.ParseShare(str("50"), str("10")); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("both given should be a validation error, got %v", err)
	}
	if s, err := valueobject.ParseShare(nil, nil); s != nil || err != nil {
		t.Errorf("neither given should be nil, nil; got %+v, %v", s, err)
	}
}

func TestShareOf(t *testing.T) {
	total := valueobject.NewMoney(1001)
	half, _ := valueobject.PercentShare(5000)
	fixed, _ := valueobject.AmountShare(valueobject.NewMoney(300))
	if got := valueobject.ShareOf(nil, total); got != total {
		t.Errorf("nil share = %v, want the whole", got)
	}
	if got := valueobject.ShareOf(&fixed, total); got.Cents != 300 {
		t.Errorf("amount share = %v, want 3.00", got)
	}
	// 50% of 10.01 is 5.005, rounded half up.
	if got := valueobject.ShareOf(&half, total); got.Cents != 501 {
		t.Errorf("percent share = %v, want 5.01", got)
	}
}

func TestSharePercentFormat(t *testing.T) {
	s, _ := valueobject.PercentShare(5000)
	if got := s.Percent(); got != "50.00" {
		t.Errorf("Percent() = %q, want 50.00", got)
	}
}

func TestSameShare(t *testing.T) {
	p50, _ := valueobject.PercentShare(5000)
	p50b, _ := valueobject.PercentShare(5000)
	p40, _ := valueobject.PercentShare(4000)
	a50, _ := valueobject.AmountShare(valueobject.NewMoney(5000))
	a50b, _ := valueobject.AmountShare(valueobject.NewMoney(5000))
	a40, _ := valueobject.AmountShare(valueobject.NewMoney(4000))
	tests := []struct {
		name string
		a, b *valueobject.Share
		want bool
	}{
		{"nil nil", nil, nil, true},
		{"nil set", nil, &p50, false},
		{"set nil", &a50, nil, false},
		{"same percent", &p50, &p50b, true},
		{"other percent", &p50, &p40, false},
		{"same amount", &a50, &a50b, true},
		{"other amount", &a50, &a40, false},
		{"percent vs amount", &p50, &a50, false},
	}
	for _, tt := range tests {
		if got := valueobject.SameShare(tt.a, tt.b); got != tt.want {
			t.Errorf("%s: SameShare = %v, want %v", tt.name, got, tt.want)
		}
	}
	if !p50.Equal(p50b) || p50.Equal(a50) {
		t.Error("Equal disagrees with SameShare")
	}
}
