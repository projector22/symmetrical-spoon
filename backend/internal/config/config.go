// SPDX-License-Identifier: GPL-3.0-or-later

// Package config loads runtime configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config is the server configuration. Every field maps to an environment
// variable; see README.md for descriptions. Empty variables fall back to
// their defaults.
type Config struct {
	Port            int           `env:"PORT"              envDefault:"8080"`
	DBPath          string        `env:"DB_PATH"           envDefault:"/data/mastermind.db"`
	AllowSignup     bool          `env:"ALLOW_SIGNUP"      envDefault:"true"`
	CookieSecure    bool          `env:"COOKIE_SECURE"     envDefault:"false"`
	SessionTTL      time.Duration `env:"SESSION_TTL"       envDefault:"720h"`
	AuthRateLimit   int           `env:"AUTH_RATE_LIMIT"   envDefault:"10"`
	LogLevel        slog.Level    `env:"LOG_LEVEL"         envDefault:"info"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT"  envDefault:"10s"`
}

// ErrInvalid wraps every validation failure.
var ErrInvalid = errors.New("invalid configuration")

// Parse builds a Config from the given environment (as returned by
// os.Environ, converted to a map) and validates it.
func Parse(environ map[string]string) (Config, error) {
	cfg, err := env.ParseAsWithOptions[Config](env.Options{Environment: environ})
	if err != nil {
		return Config{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	switch {
	case c.Port < 1 || c.Port > 65535:
		return fmt.Errorf("%w: PORT must be between 1 and 65535, got %d", ErrInvalid, c.Port)
	case c.SessionTTL < time.Minute:
		return fmt.Errorf("%w: SESSION_TTL must be at least 1m, got %s", ErrInvalid, c.SessionTTL)
	case c.AuthRateLimit < 1:
		return fmt.Errorf("%w: AUTH_RATE_LIMIT must be positive, got %d", ErrInvalid, c.AuthRateLimit)
	case c.ShutdownTimeout <= 0:
		return fmt.Errorf("%w: SHUTDOWN_TIMEOUT must be positive", ErrInvalid)
	}
	return nil
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}
