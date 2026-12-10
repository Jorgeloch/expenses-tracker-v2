package valueobject

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"

// Frequency is the unit a Recurrence repeats in.
type Frequency string

const (
	Weekly  Frequency = "WEEKLY"
	Monthly Frequency = "MONTHLY"
	Yearly  Frequency = "YEARLY"
)

// ParseFrequency validates a frequency name.
func ParseFrequency(s string) (Frequency, error) {
	f := Frequency(s)
	switch f {
	case Weekly, Monthly, Yearly:
		return f, nil
	default:
		return "", domainerr.Validation("invalid frequency %q: use WEEKLY, MONTHLY or YEARLY", s)
	}
}
