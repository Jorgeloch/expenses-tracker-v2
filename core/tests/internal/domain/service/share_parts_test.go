package service_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func pctShare(t *testing.T, s string) *valueobject.Share {
	t.Helper()
	sh, err := valueobject.ParseShare(&s, nil)
	if err != nil {
		t.Fatal(err)
	}
	return sh
}

func fixedShare(t *testing.T, s string) *valueobject.Share {
	t.Helper()
	sh, err := valueobject.ParseShare(nil, &s)
	if err != nil {
		t.Fatal(err)
	}
	return sh
}

func TestShareParts(t *testing.T) {
	cases := []struct {
		name  string
		share *valueobject.Share
		total int64
		n     int
		want  []int64
	}{
		{"no share splits the total", nil, 71052, 3, []int64{23684, 23684, 23684}},
		{"50% of 100.00 in 3", pctShare(t, "50"), 10000, 3, []int64{1667, 1667, 1666}},
		{"33.33% of 0.05 rounds half up", pctShare(t, "33.33"), 5, 1, []int64{2}},
		{"fixed 40.00 in 3", fixedShare(t, "40.00"), 10000, 3, []int64{1334, 1333, 1333}},
		{"fixed in 1", fixedShare(t, "40.00"), 10000, 1, []int64{4000}},
	}
	for _, c := range cases {
		parts, err := service.ShareParts(c.share, cents(c.total), c.n)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got := make([]int64, len(parts))
		for i, p := range parts {
			got[i] = p.Cents
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSharePartsRejectsNoParts(t *testing.T) {
	if _, err := service.ShareParts(nil, cents(100), 0); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("n = 0: %v", err)
	}
}

func TestSharePartsAddUpToTheShareOfTheTotal(t *testing.T) {
	for _, total := range []int64{1, 5, 9999, 10000, 71052, 123457} {
		for _, bps := range []string{"0.01", "33.33", "50", "66.67", "100"} {
			for n := 1; n <= 12; n++ {
				share := pctShare(t, bps)
				parts, err := service.ShareParts(share, cents(total), n)
				if err != nil {
					t.Fatal(err)
				}
				var sum int64
				for _, p := range parts {
					sum += p.Cents
				}
				if want := valueobject.ShareOf(share, cents(total)).Cents; sum != want {
					t.Errorf("%d cents, %s%%, %d parts: sum %d, want %d", total, bps, n, sum, want)
				}
			}
		}
	}
}
