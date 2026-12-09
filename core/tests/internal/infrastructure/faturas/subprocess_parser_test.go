package faturas_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/faturas"
)

// fakeParser writes a shell script standing in for `python`: it is called as
// `sh script -m src.main <pdf> -o <csv>` and behaves according to the PDF's content.
const fakeParser = `#!/bin/sh
pdf="$3"; csv="$5"
case "$(cat "$pdf")" in
ok)    printf 'bank,date,value,description,card,installments,type\nnubank,2026-10-05,50.10,Market,9420,,compra\n' > "$csv"
       echo "1 lançamentos" >&2; echo "$csv" ;;
bad)   echo "erro: Layout não reconhecido em $pdf" >&2; exit 1 ;;
slow)  sleep 5 ;;
esac
`

func setup(t *testing.T, content string) (faturas.SubprocessParser, string) {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "fake.sh")
	if err := os.WriteFile(script, []byte(fakeParser), 0o700); err != nil {
		t.Fatal(err)
	}
	pdf := filepath.Join(t.TempDir(), "invoice.pdf")
	if err := os.WriteFile(pdf, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return faturas.SubprocessParser{Command: []string{"sh", script}, Dir: dir, Timeout: time.Second}, pdf
}

func TestSubprocessParserReadsTheCSV(t *testing.T) {
	p, pdf := setup(t, "ok")
	lines, err := p.Parse(context.Background(), pdf)
	if err != nil || len(lines) != 1 || lines[0].Description != "Market" {
		t.Fatalf("Parse = %+v, %v", lines, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(pdf), "*.csv")); len(left) != 0 {
		t.Errorf("the CSV must be deleted, found %v", left)
	}
}

func TestSubprocessParserFailure(t *testing.T) {
	p, pdf := setup(t, "bad")
	_, err := p.Parse(context.Background(), pdf)
	if !errors.Is(err, domainerr.ErrValidation) {
		t.Fatalf("Parse = %v, want validation error", err)
	}
	if msg := err.Error(); !strings.Contains(msg, "Layout não reconhecido em invoice.pdf") || strings.Contains(msg, filepath.Dir(pdf)) {
		t.Errorf("message %q should keep the parser's reason without the path", msg)
	}
}

func TestSubprocessParserTimeoutAndCancel(t *testing.T) {
	p, pdf := setup(t, "slow")
	p.Timeout = 100 * time.Millisecond
	start := time.Now()
	if _, err := p.Parse(context.Background(), pdf); !errors.Is(err, domainerr.ErrValidation) || !strings.Contains(err.Error(), "took more than") {
		t.Errorf("timeout = %v", err)
	}
	if time.Since(start) > 3*time.Second {
		t.Error("the subprocess wasn't killed at the timeout")
	}

	p.Timeout = time.Minute
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	if _, err := p.Parse(ctx, pdf); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled = %v, want context.Canceled", err)
	}
}

func TestSubprocessParserMissingCommand(t *testing.T) {
	_, pdf := setup(t, "ok")
	p := faturas.SubprocessParser{Command: []string{"definitely-not-a-command-xyz"}, Dir: t.TempDir()}
	if _, err := p.Parse(context.Background(), pdf); err == nil || errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("missing command = %v, want an internal error", err)
	}
}
