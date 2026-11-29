// SPDX-License-Identifier: GPL-3.0-or-later

// Package app wires configuration, storage, the API and the embedded
// frontend into a running HTTP server. It is kept separate from package main
// so the whole startup path is testable.
package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/projector22/symmetrical-spoon/backend/internal/api"
	"github.com/projector22/symmetrical-spoon/backend/internal/auth"
	"github.com/projector22/symmetrical-spoon/backend/internal/config"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
	"github.com/projector22/symmetrical-spoon/backend/internal/version"
	"github.com/projector22/symmetrical-spoon/backend/internal/web"
)

// purgeInterval is how often expired sessions are deleted.
const purgeInterval = time.Hour

// Main is the program entry point. environ is the process environment as a
// map; output receives logs and command output.
func Main(ctx context.Context, args []string, environ map[string]string, output io.Writer) error {
	flags := flag.NewFlagSet("mastermind", flag.ContinueOnError)
	flags.SetOutput(output)
	healthcheck := flags.Bool("healthcheck", false, "probe the local server's /healthz and exit (for container health checks)")
	showVersion := flags.Bool("version", false, "print the version and exit")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if *showVersion {
		v := version.Get()
		_, err := fmt.Fprintf(output, "mastermind %s (commit %s, built %s)\n", v.Version, v.Commit, v.Date)
		return err
	}

	cfg, err := config.Parse(environ)
	if err != nil {
		return err
	}

	if *healthcheck {
		return Healthcheck(ctx, fmt.Sprintf("http://127.0.0.1:%d/healthz", cfg.Port))
	}

	logger := slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: cfg.LogLevel}))
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.Addr())
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return Run(ctx, cfg, logger, ln)
}

// Run serves on ln until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger, ln net.Listener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // stops background work on every return path

	st, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		_ = ln.Close()
		return err
	}
	defer func() { _ = st.Close() }()

	hasher, err := auth.NewHasher(bcrypt.DefaultCost)
	if err != nil {
		_ = ln.Close()
		return err
	}

	handler := api.New(api.Options{
		Store:         st,
		Hasher:        hasher,
		Logger:        logger,
		Fallback:      web.Handler(web.Embedded()),
		AllowSignup:   cfg.AllowSignup,
		CookieSecure:  cfg.CookieSecure,
		SessionTTL:    cfg.SessionTTL,
		AuthRateLimit: cfg.AuthRateLimit,
	})

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	go purgeSessions(ctx, st, logger)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	v := version.Get()
	logger.InfoContext(ctx, "listening", slog.String("addr", ln.Addr().String()), slog.String("version", v.Version))

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

type sessionPurger interface {
	PurgeExpiredSessions(ctx context.Context, now time.Time) error
}

// purgeSessions deletes expired sessions at startup and then hourly.
func purgeSessions(ctx context.Context, st sessionPurger, logger *slog.Logger) {
	ticker := time.NewTicker(purgeInterval)
	defer ticker.Stop()
	for {
		if err := st.PurgeExpiredSessions(ctx, time.Now()); err != nil && ctx.Err() == nil {
			logger.WarnContext(ctx, "purge sessions", slog.Any("err", err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Healthcheck performs a GET against url and fails unless it returns 200.
func Healthcheck(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: status %d", resp.StatusCode)
	}
	return nil
}
