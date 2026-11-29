// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse(map[string]string{})
	require.NoError(t, err)
	assert.Equal(t, Config{
		Port:            8080,
		DBPath:          "/data/mastermind.db",
		AllowSignup:     true,
		CookieSecure:    false,
		SessionTTL:      720 * time.Hour,
		AuthRateLimit:   10,
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 10 * time.Second,
	}, cfg)
	assert.Equal(t, ":8080", cfg.Addr())
}

func TestParseOverrides(t *testing.T) {
	cfg, err := Parse(map[string]string{
		"PORT":            "9000",
		"DB_PATH":         "/tmp/x.db",
		"ALLOW_SIGNUP":    "false",
		"COOKIE_SECURE":   "true",
		"SESSION_TTL":     "1h",
		"AUTH_RATE_LIMIT": "3",
		"LOG_LEVEL":       "debug",
	})
	require.NoError(t, err)
	assert.Equal(t, 9000, cfg.Port)
	assert.Equal(t, "/tmp/x.db", cfg.DBPath)
	assert.False(t, cfg.AllowSignup)
	assert.True(t, cfg.CookieSecure)
	assert.Equal(t, time.Hour, cfg.SessionTTL)
	assert.Equal(t, 3, cfg.AuthRateLimit)
	assert.Equal(t, slog.LevelDebug, cfg.LogLevel)
}

func TestEmptyValueUsesDefault(t *testing.T) {
	cfg, err := Parse(map[string]string{"DB_PATH": ""})
	require.NoError(t, err)
	assert.Equal(t, "/data/mastermind.db", cfg.DBPath)
}

func TestParseInvalid(t *testing.T) {
	tests := map[string]map[string]string{
		"port not a number": {"PORT": "abc"},
		"port too low":      {"PORT": "0"},
		"port too high":     {"PORT": "70000"},
		"short session":     {"SESSION_TTL": "10s"},
		"zero rate limit":   {"AUTH_RATE_LIMIT": "0"},
		"bad log level":     {"LOG_LEVEL": "loud"},
		"zero shutdown":     {"SHUTDOWN_TIMEOUT": "0s"},
	}
	for name, environ := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(environ)
			require.ErrorIs(t, err, ErrInvalid)
		})
	}
}
