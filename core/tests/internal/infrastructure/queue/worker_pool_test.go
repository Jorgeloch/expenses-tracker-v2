package queue_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/queue"
)

func TestWorkerPoolRunsUpToNJobsAtOnce(t *testing.T) {
	p := queue.NewWorkerPool(2, 10)
	var running, peak atomic.Int32
	release := make(chan struct{})
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		err := p.Submit(func(context.Context) {
			defer wg.Done()
			n := running.Add(1)
			for {
				old := peak.Load()
				if n <= old || peak.CompareAndSwap(old, n) {
					break
				}
			}
			<-release
			running.Add(-1)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(50 * time.Millisecond)
	if got := running.Load(); got != 2 {
		t.Errorf("%d jobs running, want 2", got)
	}
	close(release)
	wg.Wait()
	if peak.Load() != 2 {
		t.Errorf("peak = %d, want 2", peak.Load())
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestWorkerPoolFull(t *testing.T) {
	p := queue.NewWorkerPool(1, 1)
	block := make(chan struct{})
	started := make(chan struct{})
	_ = p.Submit(func(context.Context) { close(started); <-block })
	<-started
	if err := p.Submit(func(context.Context) {}); err != nil { // waits in the only slot
		t.Fatal(err)
	}
	err := p.Submit(func(context.Context) {})
	if !errors.Is(err, application.ErrQueueFull) || !errors.Is(err, domainerr.ErrUnavailable) {
		t.Errorf("third job = %v, want ErrQueueFull", err)
	}
	close(block)
	_ = p.Shutdown(context.Background())
}

func TestWorkerPoolSurvivesPanics(t *testing.T) {
	p := queue.NewWorkerPool(1, 2)
	done := make(chan struct{})
	_ = p.Submit(func(context.Context) { panic("boom") })
	_ = p.Submit(func(context.Context) { close(done) })
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("the worker died with the panicking job")
	}
	_ = p.Shutdown(context.Background())
}

func TestWorkerPoolShutdownDrainsThenRefuses(t *testing.T) {
	p := queue.NewWorkerPool(1, 5)
	var ran atomic.Int32
	for range 3 {
		_ = p.Submit(func(context.Context) { time.Sleep(10 * time.Millisecond); ran.Add(1) })
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ran.Load() != 3 {
		t.Errorf("%d of 3 queued jobs ran before shutdown returned", ran.Load())
	}
	if err := p.Submit(func(context.Context) {}); !errors.Is(err, queue.ErrClosed) {
		t.Errorf("submit after shutdown = %v", err)
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Errorf("a second shutdown = %v", err)
	}
}

func TestWorkerPoolShutdownCancelsJobsAfterTheGracePeriod(t *testing.T) {
	p := queue.NewWorkerPool(1, 1)
	canceled := make(chan struct{})
	started := make(chan struct{})
	_ = p.Submit(func(ctx context.Context) { close(started); <-ctx.Done(); close(canceled) })
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := p.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Shutdown = %v, want deadline exceeded", err)
	}
	select {
	case <-canceled:
	default:
		t.Error("Shutdown returned before the job saw its context canceled")
	}
}
