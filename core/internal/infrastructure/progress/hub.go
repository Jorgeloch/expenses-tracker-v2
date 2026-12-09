// Package progress delivers invoice import progress events to subscribers, in memory.
package progress

import (
	"sync"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// subscriberBuffer is how many events a subscriber may fall behind before intermediate
// events are dropped for it.
const subscriberBuffer = 8

// Hub implements application.ProgressHub. It only reaches subscribers of this process;
// running more than one API instance would need a shared broker instead.
type Hub struct {
	mu     sync.Mutex
	topics map[valueobject.ID]map[*subscriber]struct{}
}

type subscriber struct {
	ch     chan application.ProgressEvent
	closed bool
}

var _ application.ProgressHub = (*Hub)(nil)

// NewHub returns a hub without subscribers.
func NewHub() *Hub {
	return &Hub{topics: map[valueobject.ID]map[*subscriber]struct{}{}}
}

// Subscribe implements application.ProgressHub.
func (h *Hub) Subscribe(importID valueobject.ID) (<-chan application.ProgressEvent, func()) {
	s := &subscriber{ch: make(chan application.ProgressEvent, subscriberBuffer)}
	h.mu.Lock()
	if h.topics[importID] == nil {
		h.topics[importID] = map[*subscriber]struct{}{}
	}
	h.topics[importID][s] = struct{}{}
	h.mu.Unlock()

	cancel := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.remove(importID, s)
	}
	return s.ch, cancel
}

// Publish implements application.ProgressHub. It never blocks: a subscriber whose buffer is
// full misses the event, unless it is final, in which case the oldest buffered event makes
// room for it. After a final event every subscriber of the import is closed.
func (h *Hub) Publish(e application.ProgressEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	final := e.Status.Final()
	for s := range h.topics[e.ImportID] {
		select {
		case s.ch <- e:
		default:
			if final {
				// Make room by dropping the oldest event (unless the subscriber just read
				// it). Only Publish sends, under the lock, so the send then fits.
				select {
				case <-s.ch:
				default:
				}
				s.ch <- e
			}
		}
		if final {
			h.remove(e.ImportID, s)
		}
	}
}

// Subscribers counts the open subscriptions of an import.
func (h *Hub) Subscribers(importID valueobject.ID) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.topics[importID])
}

// remove closes a subscriber and forgets it; h.mu must be held.
func (h *Hub) remove(importID valueobject.ID, s *subscriber) {
	if s.closed {
		return
	}
	s.closed = true
	close(s.ch)
	delete(h.topics[importID], s)
	if len(h.topics[importID]) == 0 {
		delete(h.topics, importID)
	}
}
