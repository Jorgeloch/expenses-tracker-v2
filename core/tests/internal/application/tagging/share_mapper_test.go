package tagging_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
)

func TestParseShare(t *testing.T) {
	if s, err := tagging.ParseShare(nil); s != nil || err != nil {
		t.Errorf("nil = %+v, %v", s, err)
	}
	if s, err := tagging.ParseShare(percent("33.33")); err != nil || s.Bps != 3333 {
		t.Errorf("percent = %+v, %v", s, err)
	}
	if s, err := tagging.ParseShare(amount("40.00")); err != nil || s.Amount == nil || s.Amount.Cents != 4000 {
		t.Errorf("amount = %+v, %v", s, err)
	}
	p, a := "50", "10"
	if _, err := tagging.ParseShare(&dto.ShareDTO{Percent: &p, Amount: &a}); !isValidation(err) {
		t.Errorf("both given should be refused, got %v", err)
	}
	if s, err := tagging.ParseShare(&dto.ShareDTO{}); s != nil || err != nil {
		t.Errorf("an empty share means the whole amount, got %+v, %v", s, err)
	}
}

func TestToShareDTORoundTrip(t *testing.T) {
	if tagging.ToShareDTO(nil) != nil {
		t.Error("nil share should map to nil")
	}
	for _, in := range []*dto.ShareDTO{percent("50.00"), amount("40.00")} {
		s, err := tagging.ParseShare(in)
		if err != nil {
			t.Fatal(err)
		}
		out := tagging.ToShareDTO(s)
		if (in.Percent != nil && (out.Percent == nil || *out.Percent != *in.Percent)) ||
			(in.Amount != nil && (out.Amount == nil || *out.Amount != *in.Amount)) {
			t.Errorf("round trip %+v -> %+v", in, out)
		}
	}
	// A percentage always comes back with two decimals.
	s, _ := tagging.ParseShare(percent("50"))
	if got := *tagging.ToShareDTO(s).Percent; got != "50.00" {
		t.Errorf("percent formatted as %q, want 50.00", got)
	}
}

func TestParseTagID(t *testing.T) {
	if _, err := tagging.ParseTagID("not-an-id"); !isValidation(err) {
		t.Errorf("a malformed tag ID in a body is a 422, got %v", err)
	}
	f := newFixture(t)
	tag := f.tag("a", false)
	if id, err := tagging.ParseTagID(tag.ID.String()); err != nil || id != tag.ID {
		t.Errorf("ParseTagID = %v, %v", id, err)
	}
}
