// Command accounts runs operator tasks on user accounts, against the database in
// DATABASE_URL (pending migrations are applied first). It prints counts only.
//
//	accounts erase-deleted            erase the data of every deleted account (idempotent)
//	accounts purge -older-than 720h   hard-delete the accounts deleted longer ago than that
//
// The purge is the only hard delete in the system and has no default window: the operator
// gives it. There is no scheduler; run these by hand (ADR 0024).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/cli"
	"gorm.io/gorm/logger"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "accounts:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Check the arguments before connecting: a typo never touches a database.
	command := cli.Accounts{Out: os.Stdout, Now: time.Now}
	runCommand, err := command.Parse(args)
	if err != nil {
		return err
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := persistence.Open(dsn, logger.Warn)
	if err != nil {
		return err
	}
	defer persistence.Close(db)
	if err := persistence.Migrate(ctx, db); err != nil {
		return err
	}

	data := persistence.AccountDataRepository{DB: db}
	tx := persistence.TxManager{DB: db}
	command.Erase = user.EraseDeletedAccounts{AccountData: data, Tx: tx}
	command.Purge = user.PurgeDeletedAccounts{AccountData: data, Tx: tx}
	return runCommand(ctx)
}
