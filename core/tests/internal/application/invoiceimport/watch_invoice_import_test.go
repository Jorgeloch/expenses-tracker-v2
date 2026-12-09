package invoiceimport_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestWatchFollowsTheWholeProcessing(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	id := f.mustUpload(t, ctx, a.ID.String())

	w, err := f.watch.Execute(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Stop()
	if w.Current.Status != "QUEUED" || w.Current.Final {
		t.Fatalf("current = %+v", w.Current)
	}

	go f.kit.Queue.RunAll(context.Background())
	var got []string
	for e := range w.Updates {
		got = append(got, e.Status)
	}
	if want := []string{"EXTRACTING", "PROCESSING", "CONCLUDED"}; len(got) != 3 || got[0] != want[0] || got[2] != want[2] {
		t.Errorf("updates = %v, want %v", got, want)
	}
}

func TestWatchAFinishedImport(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	done := f.process(t, ctx, a.ID.String())

	w, err := f.watch.Execute(ctx, done.ID)
	if err != nil || w.Current.Status != "CONCLUDED" || !w.Current.Final {
		t.Fatalf("watch = %+v, %v", w.Current, err)
	}
	if _, open := <-w.Updates; open {
		t.Error("a finished import has no updates")
	}
	if f.kit.Hub.Subscribers(ts.MustID(t, done.ID)) != 0 {
		t.Error("no subscription should be left behind")
	}

	stranger, _ := ts.UserContext(t)
	if _, err := f.watch.Execute(stranger, done.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's import = %v, want not found", err)
	}
	if f.kit.Hub.Subscribers(ts.MustID(t, done.ID)) != 0 {
		t.Error("a refused watch must not stay subscribed")
	}
}

func TestWatchStop(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	id := f.mustUpload(t, ctx, a.ID.String())

	w, _ := f.watch.Execute(ctx, id)
	w.Stop()
	w.Stop()
	ts.Eventually(t, func() bool { return f.kit.Hub.Subscribers(ts.MustID(t, id)) == 0 })
	for range w.Updates { // closed after Stop
	}
}
