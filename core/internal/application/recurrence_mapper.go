package application

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ParseRecurrence validates a RecurrenceDTO into the domain rule.
func ParseRecurrence(in dto.RecurrenceDTO) (valueobject.Recurrence, error) {
	frequency, err := valueobject.ParseFrequency(in.Frequency)
	if err != nil {
		return valueobject.Recurrence{}, err
	}
	start, err := valueobject.ParseDate(in.Start)
	if err != nil {
		return valueobject.Recurrence{}, err
	}
	var end *string
	if in.End != nil && *in.End != "" {
		end = in.End
	}
	if end == nil {
		return valueobject.NewRecurrence(frequency, in.Interval, start, nil)
	}
	e, err := valueobject.ParseDate(*end)
	if err != nil {
		return valueobject.Recurrence{}, err
	}
	return valueobject.NewRecurrence(frequency, in.Interval, start, &e)
}

// ToRecurrenceDTO maps a rule to its DTO.
func ToRecurrenceDTO(r valueobject.Recurrence) dto.RecurrenceDTO {
	out := dto.RecurrenceDTO{Frequency: string(r.Frequency), Interval: r.Interval, Start: valueobject.FormatDate(r.Start)}
	if r.End != nil {
		end := valueobject.FormatDate(*r.End)
		out.End = &end
	}
	return out
}

// FormatOptionalID formats an optional ID for a DTO.
func FormatOptionalID(id *valueobject.ID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}
