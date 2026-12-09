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
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/auth"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/config"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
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

	router, err := buildRouter(db, cfg)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second, // invoice uploads need time
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("api listening", "port", cfg.Port)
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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// buildRouter wires repositories, auth services and use cases into the HTTP router.
func buildRouter(db *gorm.DB, cfg config.Config) (http.Handler, error) {
	users := persistence.UserRepository{DB: db}
	tx := persistence.TxManager{DB: db}
	hasher := auth.Argon2Hasher{}
	tokens := auth.JWT{Secret: cfg.JWTSecret, TTL: cfg.JWTTTL}

	dummyHash, err := hasher.Hash("timing-equalizer-not-a-real-password")
	if err != nil {
		return nil, err
	}

	return api.NewRouter(api.Deps{
		V1: v1.Deps{
			RegisterUser: user.RegisterUser{Users: users, Hasher: hasher, Tokens: tokens, Tx: tx},
			LoginUser:    user.LoginUser{Users: users, Hasher: hasher, Tokens: tokens, DummyHash: dummyHash},
			GetMe:        user.GetMe{Users: users},
			UpdateMe:     user.UpdateMe{Users: users, Tx: tx},
			DeleteMe:     user.DeleteMe{Users: users, Tx: tx},
			Tokens:       tokens,
		},
		Health:    func(ctx context.Context) error { return persistence.Ping(ctx, db) },
		ServeDocs: cfg.DocsEnabled,
	}), nil
}
