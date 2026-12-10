package application

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// ProgressEvent is a status change of an invoice import.
type ProgressEvent struct {
	ImportID valueobject.ID
	Status   valueobject.ImportStatus
	// Error says why the import failed.
	Error string
}

// ProgressHub delivers progress events to whoever is watching an import.
//
// Events aren't stored: a subscriber only gets what is published after it subscribes, and
// one that falls behind may miss intermediate events, but never the final one (see
// ImportStatus.Final). After the final event the subscription is closed.
type ProgressHub interface {
	Publish(event ProgressEvent)
	// Subscribe returns the events of the import and a function to stop receiving them,
	// which closes the channel. It is safe to call more than once.
	Subscribe(importID valueobject.ID) (events <-chan ProgressEvent, cancel func())
}
