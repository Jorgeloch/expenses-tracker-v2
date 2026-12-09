// Package queue runs background jobs in memory with a fixed pool of workers.
package queue

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// ErrClosed is returned by Submit after Shutdown.
var ErrClosed = fmt.Errorf("%w: the server is shutting down", domainerr.ErrUnavailable)

// WorkerPool implements application.JobQueue: a buffered channel of jobs consumed by a
// fixed number of goroutines.
//
// Jobs live only in memory: whatever is queued or running when the process dies is lost,
// so their owners must be able to tell (see IInvoiceImportRepository.FailInterrupted).
type WorkerPool struct {
	jobs   chan application.Job
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu     sync.RWMutex
	closed bool
}

var _ application.JobQueue = (*WorkerPool)(nil)

// NewWorkerPool starts `workers` goroutines that run jobs, with room for `size` jobs
// waiting. Both are at least 1.
func NewWorkerPool(workers, size int) *WorkerPool {
	workers, size = max(workers, 1), max(size, 1)
	ctx, cancel := context.WithCancel(context.Background())
	p := &WorkerPool{jobs: make(chan application.Job, size), ctx: ctx, cancel: cancel}
	p.wg.Add(workers)
	for range workers {
		go p.work()
	}
	return p
}

// Submit implements application.JobQueue. It never blocks: when every slot is taken it
// returns application.ErrQueueFull.
func (p *WorkerPool) Submit(job application.Job) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return ErrClosed
	}
	select {
	case p.jobs <- job:
		return nil
	default:
		return application.ErrQueueFull
	}
}

// Shutdown stops taking jobs and waits for the queued and running ones. If ctx ends first,
// it cancels the jobs' context (stopping, e.g., the parser subprocesses), waits for the
// workers to return, and returns ctx's error.
func (p *WorkerPool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.jobs)
	}
	p.mu.Unlock()

	done := make(chan struct{})
	go func() { p.wg.Wait(); close(done) }()
	select {
	case <-done:
		p.cancel()
		return nil
	case <-ctx.Done():
		p.cancel()
		<-done
		return ctx.Err()
	}
}

func (p *WorkerPool) work() {
	defer p.wg.Done()
	for job := range p.jobs {
		p.run(job)
	}
}

// run calls the job, so that a panic kills the job and not the process.
func (p *WorkerPool) run(job application.Job) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("background job panicked", "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
		}
	}()
	job(p.ctx)
}
