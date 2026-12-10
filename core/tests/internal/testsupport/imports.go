package testsupport

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/progress"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/tempfiles"
	v1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"
)

// FakePDF is the smallest content the upload accepts as a PDF.
const FakePDF = "%PDF-1.7\n% fake invoice\n"

// FakeParser implements application.InvoiceParser with fixed lines (or a fixed error).
type FakeParser struct {
	mu    sync.Mutex
	Lines []valueobject.InvoiceLine
	Err   error
	// Paths records the file of each call.
	Paths []string
}

// Parse implements application.InvoiceParser.
func (p *FakeParser) Parse(ctx context.Context, path string) ([]valueobject.InvoiceLine, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Paths = append(p.Paths, path)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return p.Lines, p.Err
}

// ManualQueue implements application.JobQueue: jobs wait until the test runs them.
type ManualQueue struct {
	mu   sync.Mutex
	jobs []application.Job
	// Full makes Submit fail with application.ErrQueueFull.
	Full bool
}

// Submit implements application.JobQueue.
func (q *ManualQueue) Submit(job application.Job) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.Full {
		return application.ErrQueueFull
	}
	q.jobs = append(q.jobs, job)
	return nil
}

// Pending counts the jobs waiting.
func (q *ManualQueue) Pending() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.jobs)
}

// RunAll runs the waiting jobs, in order, with ctx.
func (q *ManualQueue) RunAll(ctx context.Context) {
	q.mu.Lock()
	jobs := q.jobs
	q.jobs = nil
	q.mu.Unlock()
	for _, job := range jobs {
		job(ctx)
	}
}

// ImportKit is the set of import ports used by tests: the real hub and temp file store,
// a fake parser and a manual queue.
type ImportKit struct {
	Parser *FakeParser
	Queue  *ManualQueue
	Hub    *progress.Hub
	Files  tempfiles.Store
}

// NewImportKit builds an ImportKit whose files live in a test temp dir.
func NewImportKit(t *testing.T) *ImportKit {
	t.Helper()
	files, err := tempfiles.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &ImportKit{Parser: &FakeParser{}, Queue: &ManualQueue{}, Hub: progress.NewHub(), Files: files}
}

// Services returns the kit as the v1 import services, with a maxBytes upload limit (0 for
// the default).
func (k *ImportKit) Services(maxBytes int64) v1.ImportServices {
	return v1.ImportServices{Parser: k.Parser, Queue: k.Queue, Hub: k.Hub, Files: k.Files, MaxBytes: maxBytes}
}

// Line builds a valid invoice line for tests; card and installment are optional
// ("" and nil).
func Line(t *testing.T, bank, date, amount, description, card string, kind valueobject.ExpenseKind, installment *valueobject.InstallmentRef) valueobject.InvoiceLine {
	t.Helper()
	d, err := valueobject.ParseDate(date)
	if err != nil {
		t.Fatal(err)
	}
	m, err := valueobject.ParseMoney(amount)
	if err != nil {
		t.Fatal(err)
	}
	l, err := valueobject.NewInvoiceLine(valueobject.InvoiceLine{
		Bank: bank, Date: d, Amount: m, Description: description, CardDigits: card, Kind: kind, Installment: installment,
	})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// Eventually polls cond until it is true or a second passes.
func Eventually(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met within 1s")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
