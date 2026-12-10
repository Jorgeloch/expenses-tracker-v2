package service

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Occurrence is one dated amount produced by a recurrence rule after its overrides.
type Occurrence struct {
	Date   time.Time
	Amount valueobject.Money
	// Overridden is true when an override changed this occurrence's amount.
	Overridden bool
}

// ExpandOccurrences lists the occurrences of rule between from and to (inclusive), each with
// amount unless an override for that date changes it. Skipped occurrences are left out.
// Overrides of dates that aren't occurrences are ignored.
func ExpandOccurrences(rule valueobject.Recurrence, amount valueobject.Money, overrides []entity.OccurrenceOverride, from, to time.Time) []Occurrence {
	byDate := make(map[time.Time]entity.OccurrenceOverride, len(overrides))
	for _, o := range overrides {
		byDate[o.Date] = o
	}

	var out []Occurrence
	for _, date := range rule.Occurrences(from, to) {
		occ := Occurrence{Date: date, Amount: amount}
		if o, ok := byDate[date]; ok {
			if o.Skipped {
				continue
			}
			occ.Amount, occ.Overridden = *o.Amount, true
		}
		out = append(out, occ)
	}
	return out
}
