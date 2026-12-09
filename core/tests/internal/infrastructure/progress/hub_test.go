package progress_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/progress"
)

func newID(t *testing.T) vo.ID {
	t.Helper()
	id, err := vo.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func drain(ch <-chan application.ProgressEvent) []vo.ImportStatus {
	var got []vo.ImportStatus
	for e := range ch {
		got = append(got, e.Status)
	}
	return got
}

func TestHubFanOutAndCloseOnFinal(t *testing.T) {
	h := progress.NewHub()
	id, other := newID(t), newID(t)
	a, _ := h.Subscribe(id)
	b, _ := h.Subscribe(id)
	c, cancelC := h.Subscribe(other)
	defer cancelC()

	h.Publish(application.ProgressEvent{ImportID: id, Status: vo.ImportExtracting})
	h.Publish(application.ProgressEvent{ImportID: id, Status: vo.ImportConcluded})

	for name, ch := range map[string]<-chan application.ProgressEvent{"a": a, "b": b} {
		if got := drain(ch); len(got) != 2 || got[1] != vo.ImportConcluded {
			t.Errorf("subscriber %s got %v", name, got)
		}
	}
	if h.Subscribers(id) != 0 {
		t.Error("a final event closes the subscriptions")
	}
	select {
	case e := <-c:
		t.Errorf("another import's subscriber got %+v", e)
	default:
	}
}

func TestHubSlowSubscriberStillGetsTheFinalEvent(t *testing.T) {
	h := progress.NewHub()
	id := newID(t)
	ch, _ := h.Subscribe(id)
	for range 20 { // more than the buffer, never read
		h.Publish(application.ProgressEvent{ImportID: id, Status: vo.ImportProcessing})
	}
	h.Publish(application.ProgressEvent{ImportID: id, Status: vo.ImportFailed, Error: "x"})
	got := drain(ch)
	if len(got) == 0 || got[len(got)-1] != vo.ImportFailed {
		t.Errorf("got %v, want it to end with FAILED", got)
	}
}

func TestHubCancel(t *testing.T) {
	h := progress.NewHub()
	id := newID(t)
	ch, cancel := h.Subscribe(id)
	cancel()
	cancel() // safe twice
	if _, open := <-ch; open {
		t.Error("cancel closes the channel")
	}
	h.Publish(application.ProgressEvent{ImportID: id, Status: vo.ImportConcluded}) // no panic
	if h.Subscribers(id) != 0 {
		t.Error("canceled subscribers are forgotten")
	}
}
