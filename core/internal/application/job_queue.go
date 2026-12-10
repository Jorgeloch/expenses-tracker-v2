package application

import (
	"context"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// Job is work run in the background by a JobQueue. ctx is canceled when the queue shuts
// down; a job should stop soon after.
type Job func(ctx context.Context)

// JobQueue runs jobs in the background, a few at a time.
type JobQueue interface {
	// Submit queues the job without waiting. It returns ErrQueueFull when the queue can't
	// take more jobs.
	Submit(job Job) error
}

// ErrQueueFull is returned by JobQueue.Submit when there's no room for another job.
var ErrQueueFull = fmt.Errorf("%w: too many invoices are being processed; try again in a few minutes", domainerr.ErrUnavailable)
