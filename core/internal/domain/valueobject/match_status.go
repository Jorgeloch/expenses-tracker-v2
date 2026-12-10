package valueobject

// MatchStatus is how an invoice row compares with what is stored for the bill.
type MatchStatus string

const (
	// Matched rows are already stored.
	Matched MatchStatus = "MATCHED"
	// Missing rows aren't stored; confirming the import can add them.
	Missing MatchStatus = "MISSING"
	// UnknownCard rows are missing and charged to a card that isn't registered; confirming
	// creates the card.
	UnknownCard MatchStatus = "UNKNOWN_CARD"
	// Extra rows are stored for the bill but aren't on the invoice. They are only shown,
	// never deleted.
	Extra MatchStatus = "EXTRA"
)

// Addable reports whether confirming an import can add a row with this status.
func (s MatchStatus) Addable() bool { return s == Missing || s == UnknownCard }
