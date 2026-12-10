package valueobject

// ExpenseSource records how an expense entered the system.
type ExpenseSource string

const (
	// SourceManual expenses were typed in by the user.
	SourceManual ExpenseSource = "MANUAL"
	// SourceInvoice expenses were added from an uploaded credit-card invoice (phase 5).
	SourceInvoice ExpenseSource = "INVOICE"
)
