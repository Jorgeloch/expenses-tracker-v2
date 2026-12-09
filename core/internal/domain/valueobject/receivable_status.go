package valueobject

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"

// ReceivableStatus says where a line of what a person owes stands: owed lines are DUE
// (already charged) or UPCOMING; repayments are RECEIVED or EXPECTED (dated in the future).
type ReceivableStatus string

const (
	ReceivableDue      ReceivableStatus = "DUE"
	ReceivableUpcoming ReceivableStatus = "UPCOMING"
	ReceivableReceived ReceivableStatus = "RECEIVED"
	ReceivableExpected ReceivableStatus = "EXPECTED"
)

// ParseReceivableStatus validates a status name (exact values).
func ParseReceivableStatus(s string) (ReceivableStatus, error) {
	st := ReceivableStatus(s)
	switch st {
	case ReceivableDue, ReceivableUpcoming, ReceivableReceived, ReceivableExpected:
		return st, nil
	default:
		return "", domainerr.Validation("invalid status %q: use DUE, UPCOMING, RECEIVED or EXPECTED", s)
	}
}
