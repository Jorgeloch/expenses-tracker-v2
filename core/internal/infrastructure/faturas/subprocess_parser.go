package faturas

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// DefaultTimeout is how long one parse may take when Timeout isn't set.
const DefaultTimeout = 60 * time.Second

// SubprocessParser implements application.InvoiceParser by running
//
//	<Command...> -m src.main <pdf> -o <csv>
//
// in Dir (the scripts/faturas project) and reading the CSV it writes.
type SubprocessParser struct {
	// Command is the interpreter and its arguments, e.g. ["uv", "run", "python"].
	Command []string
	// Dir is the parser project's directory; its imports are relative to it.
	Dir     string
	Timeout time.Duration
}

var _ application.InvoiceParser = SubprocessParser{}

// maxStderr caps how much of the parser's error output is kept.
const maxStderr = 4 << 10

// Parse implements application.InvoiceParser.
func (p SubprocessParser) Parse(ctx context.Context, pdfPath string) ([]valueobject.InvoiceLine, error) {
	if len(p.Command) == 0 {
		return nil, errors.New("faturas: no parser command configured")
	}
	timeout := p.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	out, err := os.CreateTemp(filepath.Dir(pdfPath), "invoice-*.csv")
	if err != nil {
		return nil, err
	}
	csvPath := out.Name()
	_ = out.Close()
	defer os.Remove(csvPath)

	args := append(append([]string{}, p.Command[1:]...), "-m", "src.main", pdfPath, "-o", csvPath)
	cmd := exec.CommandContext(ctx, p.Command[0], args...)
	cmd.Dir = p.Dir
	killProcessGroup(cmd)
	cmd.WaitDelay = 5 * time.Second // don't hang on children that keep the pipes open
	var stderr limitedBuffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return nil, domainerr.Validation("reading the invoice took more than %s", timeout)
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case errors.As(err, &exit):
			return nil, domainerr.Validation("the invoice couldn't be read: %s", parserMessage(stderr.String()))
		default:
			return nil, fmt.Errorf("faturas: running the parser: %w", err)
		}
	}

	f, err := os.Open(csvPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadCSV(f)
}

// parserMessage picks the parser's error line ("erro: …") out of its stderr, dropping file
// paths, which mean nothing to the user and reveal the server's layout.
func parserMessage(stderr string) string {
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	msg := strings.TrimSpace(lines[len(lines)-1])
	for _, l := range lines {
		if after, ok := strings.CutPrefix(strings.TrimSpace(l), "erro: "); ok {
			msg = after
			break
		}
	}
	var words []string
	for _, w := range strings.Fields(msg) {
		if strings.Contains(w, string(filepath.Separator)) {
			w = filepath.Base(strings.Trim(w, `'"`))
		}
		words = append(words, w)
	}
	if len(words) == 0 {
		return "unknown error"
	}
	return strings.Join(words, " ")
}

// limitedBuffer keeps the first maxStderr bytes written to it.
type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := maxStderr - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}
