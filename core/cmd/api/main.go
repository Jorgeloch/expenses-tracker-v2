// Command api runs the expenses tracker REST API.
//
// Configuration comes from environment variables (see internal/infrastructure/config).
// Pending database migrations are applied on startup.
//
// The HTTP layer is in internal/presentation: controller contracts and OpenAPI annotations
// in docs/<version>, implementations in api/<version>.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/auth"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/config"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/faturas"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/progress"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/queue"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/ratelimit"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/tempfiles"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api"
	v1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := persistence.Open(cfg.DatabaseURL, logger.Warn)
	if err != nil {
		return err
	}
	defer persistence.Close(db)

	if err := persistence.Migrate(ctx, db); err != nil {
		return err
	}

	// The import queue lives in memory: what a previous run left unfinished is lost.
	files, err := tempfiles.NewStore(cfg.Imports.TempDir)
	if err != nil {
		return err
	}
	if n, err := files.Clean(); err != nil {
		return err
	} else if n > 0 {
		slog.Info("removed leftover uploads", "files", n)
	}
	if n, err := (persistence.InvoiceImportRepository{DB: db}).FailInterrupted(ctx, invoiceimport.InterruptedReason); err != nil {
		return err
	} else if n > 0 {
		slog.Warn("invoice imports interrupted by the last shutdown were marked as failed", "imports", n)
	}
	pool := queue.NewWorkerPool(cfg.Imports.Workers, cfg.Imports.QueueSize)

	router, err := buildRouter(db, cfg, v1.ImportServices{
		Parser: faturas.SubprocessParser{
			Command: cfg.Imports.ParserCommand,
			Dir:     cfg.Imports.ParserDir,
			Timeout: cfg.Imports.Timeout,
		},
		Queue:    pool,
		Hub:      progress.NewHub(),
		Files:    files,
		MaxBytes: cfg.Imports.MaxBytes,
	})
	if err != nil {
		return err
	}

	// Requests get a context canceled at shutdown, so open event streams end and
	// srv.Shutdown doesn't wait for them.
	requestsCtx, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		BaseContext:       func(net.Listener) context.Context { return requestsCtx },
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second, // invoice uploads need time
		WriteTimeout:      60 * time.Second, // event streams lift it for themselves
		IdleTimeout:       120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("api listening", "port", cfg.Port, "importWorkers", cfg.Imports.Workers)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cancelRequests()
	httpErr := srv.Shutdown(shutdownCtx)
	// Queued and running imports get the rest of the grace period; then their parsers are
	// killed and they are marked as interrupted.
	if err := pool.Shutdown(shutdownCtx); err != nil {
		slog.Warn("invoice imports didn't finish before shutdown", "error", err)
	}
	return httpErr
}

// buildRouter wires repositories, auth services and use cases into the HTTP router.
func buildRouter(db *gorm.DB, cfg config.Config, imports v1.ImportServices) (http.Handler, error) {
	hasher := auth.Argon2Hasher{}
	dummyHash, err := hasher.Hash("timing-equalizer-not-a-real-password")
	if err != nil {
		return nil, err
	}

	deps := v1.BuildDeps(v1.Repositories{
		Users:             persistence.UserRepository{DB: db},
		Banks:             persistence.BankRepository{DB: db},
		BankAccounts:      persistence.BankAccountRepository{DB: db},
		Cards:             persistence.CardRepository{DB: db},
		Expenses:          persistence.ExpenseRepository{DB: db},
		Incomes:           persistence.IncomeRepository{DB: db},
		RecurringExpenses: persistence.RecurringExpenseRepository{DB: db},
		Overrides:         persistence.OccurrenceOverrideRepository{DB: db},
		InvoiceImports:    persistence.InvoiceImportRepository{DB: db},
		Tags:              persistence.TagRepository{DB: db},
		TagRules:          persistence.TagRuleRepository{DB: db},
		TagAssignments:    persistence.TagAssignmentRepository{DB: db},
		AccountData:       persistence.AccountDataRepository{DB: db},
		RefreshTokens:     persistence.RefreshTokenRepository{DB: db},
		Tx:                persistence.TxManager{DB: db},
	}, v1.Services{
		Hasher:         hasher,
		Tokens:         auth.JWT{Secret: cfg.JWTSecret, TTL: cfg.JWTTTL},
		RefreshTokens:  auth.OpaqueTokens{},
		AccessTTL:      cfg.JWTTTL,
		RefreshIdleTTL: cfg.RefreshIdleTTL,
		RefreshMaxTTL:  cfg.RefreshMaxTTL,
		Limiters: v1.Limiters{
			LoginIP:    limiter(cfg.RateLimits.LoginIP),
			LoginEmail: limiter(cfg.RateLimits.LoginEmail),
			RegisterIP: limiter(cfg.RateLimits.RegisterIP),
			RefreshIP:  limiter(cfg.RateLimits.RefreshIP),
		},
		DummyHash: dummyHash,
		Imports:   imports,
	})

	return api.NewRouter(api.Deps{
		V1:             deps,
		Health:         func(ctx context.Context) error { return persistence.Ping(ctx, db) },
		ServeDocs:      cfg.DocsEnabled,
		TrustedProxies: cfg.TrustedProxies,
	})
}

// limiter builds the in-memory limiter of a configured limit; nil (no limit) when it is off.
// It returns the interface, never a typed nil pointer.
func limiter(l config.Limit) application.AttemptLimiter {
	if l.Max <= 0 {
		return nil
	}
	return &ratelimit.FixedWindow{Limit: l.Max, Window: l.Window}
}
