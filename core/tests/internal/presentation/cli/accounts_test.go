package cli_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/cli"
)

var now = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

type fakeErase struct {
	before time.Time
	calls  int
	out    dto.EraseDeletedAccountsResponseDTO
	err    error
}

func (f *fakeErase) Execute(_ context.Context, in dto.EraseDeletedAccountsRequestDTO) (dto.EraseDeletedAccountsResponseDTO, error) {
	f.calls++
	f.before = in.Before
	return f.out, f.err
}

type fakePurge struct {
	before time.Time
	calls  int
	out    dto.PurgeDeletedAccountsResponseDTO
	err    error
}

func (f *fakePurge) Execute(_ context.Context, in dto.PurgeDeletedAccountsRequestDTO) (dto.PurgeDeletedAccountsResponseDTO, error) {
	f.calls++
	f.before = in.Before
	return f.out, f.err
}

type rig struct {
	erase *fakeErase
	purge *fakePurge
	out   *bytes.Buffer
	cmd   cli.Accounts
}

func newRig() rig {
	r := rig{erase: &fakeErase{}, purge: &fakePurge{}, out: &bytes.Buffer{}}
	r.cmd = cli.Accounts{Erase: r.erase, Purge: r.purge, Out: r.out, Now: func() time.Time { return now }}
	return r
}

func TestAccountsEraseDeleted(t *testing.T) {
	r := newRig()
	r.erase.out.Erased = 15

	if err := r.cmd.Run(context.Background(), []string{"erase-deleted"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if r.erase.calls != 1 || !r.erase.before.Equal(now) || r.purge.calls != 0 {
		t.Errorf("erase calls = %d before %v, purge calls = %d", r.erase.calls, r.erase.before, r.purge.calls)
	}
	if got := strings.TrimSpace(r.out.String()); got != "erased 15 accounts" {
		t.Errorf("output = %q", got)
	}
}

func TestAccountsPurgeOlderThan(t *testing.T) {
	for _, tt := range []struct {
		arg  string
		want time.Time
	}{
		{"720h", now.Add(-720 * time.Hour)},
		{"0s", now},
		{"90m", now.Add(-90 * time.Minute)},
	} {
		t.Run(tt.arg, func(t *testing.T) {
			r := newRig()
			r.purge.out.Purged = 2
			if err := r.cmd.Run(context.Background(), []string{"purge", "-older-than", tt.arg}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if r.purge.calls != 1 || !r.purge.before.Equal(tt.want) {
				t.Errorf("purge calls = %d before %v, want 1 before %v", r.purge.calls, r.purge.before, tt.want)
			}
			if got := strings.TrimSpace(r.out.String()); got != "purged 2 accounts" {
				t.Errorf("output = %q", got)
			}
		})
	}
}

func TestAccountsRejectsBadInvocations(t *testing.T) {
	for name, args := range map[string][]string{
		"no command":           {},
		"unknown command":      {"wipe"},
		"purge without a flag": {"purge"},
		"purge empty duration": {"purge", "-older-than", ""},
		"purge bad duration":   {"purge", "-older-than", "soon"},
		"purge negative":       {"purge", "-older-than", "-1h"},
		"purge unknown flag":   {"purge", "-older-than", "1h", "-force"},
		"purge extra argument": {"purge", "-older-than", "1h", "now"},
		"erase-deleted a flag": {"erase-deleted", "-older-than", "1h"},
		"erase-deleted an arg": {"erase-deleted", "now"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig()
			if err := r.cmd.Run(context.Background(), args); err == nil {
				t.Error("Run succeeded, want an error")
			}
			if r.erase.calls != 0 || r.purge.calls != 0 {
				t.Errorf("a use case ran (erase %d, purge %d)", r.erase.calls, r.purge.calls)
			}
		})
	}
}

func TestAccountsReportsPartialCountOnError(t *testing.T) {
	boom := errors.New("boom")
	r := newRig()
	r.purge.out.Purged, r.purge.err = 3, boom
	if err := r.cmd.Run(context.Background(), []string{"purge", "-older-than", "1h"}); !errors.Is(err, boom) {
		t.Fatalf("Run = %v, want the use case error", err)
	}
	if !strings.Contains(r.out.String(), "purged 3 accounts") {
		t.Errorf("output = %q, want the count done before the error", r.out)
	}

	r = newRig()
	r.erase.out.Erased, r.erase.err = 1, boom
	if err := r.cmd.Run(context.Background(), []string{"erase-deleted"}); !errors.Is(err, boom) {
		t.Fatalf("Run = %v, want the use case error", err)
	}
	if !strings.Contains(r.out.String(), "erased 1 accounts") {
		t.Errorf("output = %q, want the count done before the error", r.out)
	}
}

func TestAccountsParseValidatesWithoutRunning(t *testing.T) {
	r := newRig()
	for _, args := range [][]string{{}, {"wipe"}, {"purge"}, {"purge", "-older-than", "soon"}, {"purge", "-older-than", "-1h"}, {"erase-deleted", "now"}} {
		if run, err := r.cmd.Parse(args); err == nil || run != nil {
			t.Errorf("Parse(%v) = (run: %v), %v; want an error and nothing to run", args, run != nil, err)
		}
	}
	for _, args := range [][]string{{"erase-deleted"}, {"purge", "-older-than", "0s"}} {
		run, err := r.cmd.Parse(args)
		if err != nil || run == nil {
			t.Fatalf("Parse(%v) = (run: %v), %v", args, run != nil, err)
		}
	}
	if r.erase.calls != 0 || r.purge.calls != 0 {
		t.Error("Parse must not run a use case")
	}

	// The returned function uses the use cases set after parsing (main connects in between).
	late := &fakeErase{}
	cmd := cli.Accounts{Out: &bytes.Buffer{}, Now: func() time.Time { return now }}
	run, err := cmd.Parse([]string{"erase-deleted"})
	if err != nil {
		t.Fatal(err)
	}
	cmd.Erase = late
	if err := run(context.Background()); err != nil || late.calls != 1 {
		t.Errorf("run = %v, calls %d; want 1 call on the use case set after Parse", err, late.calls)
	}
}
