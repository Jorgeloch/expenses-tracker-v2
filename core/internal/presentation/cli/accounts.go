// Package cli is the command-line presentation: the operator commands of cmd/accounts.
// Like the HTTP controllers, it only translates arguments to use-case calls and back.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
)

// Usage is the help text of the accounts command.
const Usage = `usage:
  accounts erase-deleted              erase the data of every deleted account (idempotent)
  accounts purge -older-than <dur>    hard-delete every account deleted longer ago than <dur>
                                      (e.g. 720h; 0s purges every deleted account); no default`

// EraseDeletedAccounts is the use case user.EraseDeletedAccounts.
type EraseDeletedAccounts interface {
	Execute(ctx context.Context, in dto.EraseDeletedAccountsRequestDTO) (dto.EraseDeletedAccountsResponseDTO, error)
}

// PurgeDeletedAccounts is the use case user.PurgeDeletedAccounts.
type PurgeDeletedAccounts interface {
	Execute(ctx context.Context, in dto.PurgeDeletedAccountsRequestDTO) (dto.PurgeDeletedAccountsResponseDTO, error)
}

// Accounts runs the operator commands on accounts. It prints counts only, never data.
type Accounts struct {
	Erase EraseDeletedAccounts
	Purge PurgeDeletedAccounts
	Out   io.Writer
	// Now is the clock the cutoffs are measured from.
	Now func() time.Time
}

// Run parses args and runs the command they name.
func (c *Accounts) Run(ctx context.Context, args []string) error {
	run, err := c.Parse(args)
	if err != nil {
		return err
	}
	return run(ctx)
}

// Parse checks args (args[0] is the command) without running anything or needing the use
// cases, so a typo is caught before any database is touched. The returned function runs
// the command with the use cases set at that time.
func (c *Accounts) Parse(args []string) (func(context.Context) error, error) {
	if len(args) == 0 {
		return nil, errors.New("missing command\n" + Usage)
	}
	switch args[0] {
	case "erase-deleted":
		return c.parseEraseDeleted(args[1:])
	case "purge":
		return c.parsePurge(args[1:])
	default:
		return nil, fmt.Errorf("unknown command %q\n%s", args[0], Usage)
	}
}

func (c *Accounts) parseEraseDeleted(args []string) (func(context.Context) error, error) {
	fs := c.flags("erase-deleted")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("erase-deleted takes no arguments, got %q", fs.Arg(0))
	}
	return func(ctx context.Context) error {
		out, err := c.Erase.Execute(ctx, dto.EraseDeletedAccountsRequestDTO{Before: c.Now()})
		fmt.Fprintf(c.Out, "erased %d accounts\n", out.Erased)
		return err
	}, nil
}

func (c *Accounts) parsePurge(args []string) (func(context.Context) error, error) {
	fs := c.flags("purge")
	olderThan := fs.String("older-than", "", "required: purge accounts deleted longer ago than this duration (e.g. 720h, 0s)")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("purge takes no arguments, got %q", fs.Arg(0))
	}
	if *olderThan == "" {
		return nil, errors.New("purge needs -older-than <duration> (no default: it deletes data for good)\n" + Usage)
	}
	age, err := time.ParseDuration(*olderThan)
	if err != nil {
		return nil, fmt.Errorf("invalid -older-than: %w", err)
	}
	if age < 0 {
		return nil, errors.New("-older-than can't be negative")
	}
	return func(ctx context.Context) error {
		out, err := c.Purge.Execute(ctx, dto.PurgeDeletedAccountsRequestDTO{Before: c.Now().Add(-age)})
		fmt.Fprintf(c.Out, "purged %d accounts\n", out.Purged)
		return err
	}, nil
}

func (c *Accounts) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(c.Out)
	return fs
}
