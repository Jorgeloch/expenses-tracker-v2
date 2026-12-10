package invoiceimport

import (
	"context"
	"sync"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Watch is a subscription to the progress of an import.
type Watch struct {
	// Current is the status when the subscription started. When it is final, Updates is
	// already closed.
	Current dto.ProgressEventDTO
	// Updates receives the later status changes and is closed after the final one (or by
	// Stop).
	Updates <-chan dto.ProgressEventDTO
	// Stop ends the subscription. Call it when the client goes away; calling it again is a
	// no-op.
	Stop func()
}

// WatchInvoiceImport subscribes to the progress of one of the user's imports.
type WatchInvoiceImport struct {
	Imports repository.IInvoiceImportRepository
	Hub     application.ProgressHub
}

// Execute subscribes first and reads the current status after, so no change is lost in
// between; changes already reflected in the current status aren't sent again.
func (uc WatchInvoiceImport) Execute(ctx context.Context, id string) (Watch, error) {
	// Ownership is checked by findImport; subscribing first to an ID that turns out not
	// to be visible is harmless, since nothing is sent before the check.
	importID, err := application.ParseResourceID(id, "invoice import")
	if err != nil {
		return Watch{}, err
	}
	events, cancel := uc.Hub.Subscribe(importID)
	imp, err := findImport(ctx, uc.Imports, id)
	if err != nil {
		cancel()
		return Watch{}, err
	}

	current := toProgressEventDTO(progressOf(imp))
	out := make(chan dto.ProgressEventDTO, 4)
	if current.Final {
		cancel()
		close(out)
		return Watch{Current: current, Updates: out, Stop: func() {}}, nil
	}

	done := make(chan struct{})
	var once sync.Once
	stop := func() { once.Do(func() { close(done); cancel() }) }
	go func() {
		defer close(out)
		last := rank(imp.Status)
		for e := range events {
			if rank(e.Status) <= last {
				continue
			}
			last = rank(e.Status)
			select {
			case out <- toProgressEventDTO(e):
			case <-done:
				return
			}
			if e.Status.Final() {
				return
			}
		}
	}()
	return Watch{Current: current, Updates: out, Stop: stop}, nil
}

// rank orders the statuses along the import's life.
func rank(s valueobject.ImportStatus) int {
	switch s {
	case valueobject.ImportQueued:
		return 0
	case valueobject.ImportExtracting:
		return 1
	case valueobject.ImportProcessing:
		return 2
	case valueobject.ImportConcluded, valueobject.ImportFailed:
		return 3
	default: // CONFIRMED
		return 4
	}
}
