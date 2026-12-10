package valueobject

// ImportStatus is the stage of an invoice import:
//
//	QUEUED → EXTRACTING → PROCESSING → CONCLUDED → CONFIRMED
//	   (any stage before CONCLUDED) → FAILED
//
// EXTRACTING runs the PDF parser; PROCESSING maps the rows and matches them against the
// stored transactions; CONCLUDED means the preview is ready for the user to approve.
type ImportStatus string

const (
	ImportQueued     ImportStatus = "QUEUED"
	ImportExtracting ImportStatus = "EXTRACTING"
	ImportProcessing ImportStatus = "PROCESSING"
	ImportConcluded  ImportStatus = "CONCLUDED"
	ImportConfirmed  ImportStatus = "CONFIRMED"
	ImportFailed     ImportStatus = "FAILED"
)

// InProgress reports whether the import is still being processed by a worker.
func (s ImportStatus) InProgress() bool {
	return s == ImportQueued || s == ImportExtracting || s == ImportProcessing
}

// Final reports whether the processing ended: the status won't change until the user acts
// (CONCLUDED) or ever again (CONFIRMED, FAILED).
func (s ImportStatus) Final() bool { return !s.InProgress() }

// Predecessors lists the statuses an import can move to s from.
func (s ImportStatus) Predecessors() []ImportStatus {
	switch s {
	case ImportExtracting:
		return []ImportStatus{ImportQueued}
	case ImportProcessing:
		return []ImportStatus{ImportExtracting}
	case ImportConcluded:
		return []ImportStatus{ImportProcessing}
	case ImportConfirmed:
		return []ImportStatus{ImportConcluded}
	case ImportFailed:
		return []ImportStatus{ImportQueued, ImportExtracting, ImportProcessing}
	default:
		return nil
	}
}
