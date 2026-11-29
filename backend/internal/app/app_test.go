// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/projector22/symmetrical-spoon/backend/internal/config"
)

func discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	return ln
}

func testConfig(t *testing.T) config.Config {
	t.Helper()
	cfg, err := config.Parse(map[string]string{"DB_PATH": filepath.Join(t.TempDir(), "app.db")})
	require.NoError(t, err)
	return cfg
}

func TestRunServesAndShutsDown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ln := listen(t)
	base := "http://" + ln.Addr().String()

	done := make(chan error, 1)
	go func() { done <- Run(ctx, testConfig(t), discard(), ln) }()

	require.Eventually(t, func() bool { return Healthcheck(ctx, base+"/healthz") == nil },
		5*time.Second, 20*time.Millisecond)

	// The SPA fallback answers non-API paths.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/history", http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestRunFailsOnBadDatabasePath(t *testing.T) {
	cfg := testConfig(t)
	cfg.DBPath = filepath.Join(t.TempDir(), "missing", "dir", "x.db")
	err := Run(context.Background(), cfg, discard(), listen(t))
	require.Error(t, err)
}

func TestRunReportsServeError(t *testing.T) {
	ln := listen(t)
	require.NoError(t, ln.Close()) // Serve fails immediately on a closed listener.
	err := Run(context.Background(), testConfig(t), discard(), ln)
	require.ErrorContains(t, err, "serve")
}

func TestMainVersion(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, Main(context.Background(), []string{"--version"}, nil, &out))
	assert.Contains(t, out.String(), "mastermind dev")
}

func TestMainBadFlag(t *testing.T) {
	err := Main(context.Background(), []string{"--nope"}, nil, io.Discard)
	require.Error(t, err)
	assert.False(t, errors.Is(err, flag.ErrHelp))
}

func TestMainBadConfig(t *testing.T) {
	err := Main(context.Background(), nil, map[string]string{"PORT": "0"}, io.Discard)
	require.ErrorIs(t, err, config.ErrInvalid)
}

func TestMainHealthcheck(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer ok.Close()
	port := strconv.Itoa(ok.Listener.Addr().(*net.TCPAddr).Port)
	require.NoError(t, Main(context.Background(), []string{"--healthcheck"}, map[string]string{"PORT": port}, io.Discard))
}

func TestMainListenError(t *testing.T) {
	ln := listen(t)
	defer func() { _ = ln.Close() }()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	err := Main(context.Background(), nil, map[string]string{
		"PORT":    port,
		"DB_PATH": filepath.Join(t.TempDir(), "x.db"),
	}, io.Discard)
	require.ErrorContains(t, err, "listen")
}

func TestMainRunsUntilCancelled(t *testing.T) {
	ln := listen(t)
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	require.NoError(t, ln.Close())

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Main(ctx, nil, map[string]string{
			"PORT":    port,
			"DB_PATH": filepath.Join(t.TempDir(), "x.db"),
		}, io.Discard)
	}()
	require.Eventually(t, func() bool {
		return Healthcheck(ctx, "http://127.0.0.1:"+port+"/healthz") == nil
	}, 5*time.Second, 20*time.Millisecond)
	cancel()
	require.NoError(t, <-done)
}

func TestHealthcheckFailures(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer bad.Close()
	require.ErrorContains(t, Healthcheck(context.Background(), bad.URL), "status 503")

	ln := listen(t)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	require.Error(t, Healthcheck(context.Background(), "http://"+addr+"/healthz"))

	require.Error(t, Healthcheck(context.Background(), "http://bad host/"))
}

type fakePurger struct {
	mu    sync.Mutex
	calls int
	err   error
}

func (f *fakePurger) PurgeExpiredSessions(context.Context, time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.err
}

func TestPurgeSessionsLogsErrorsAndStops(t *testing.T) {
	var logs bytes.Buffer
	var mu sync.Mutex
	logger := slog.New(slog.NewTextHandler(&lockedWriter{w: &logs, mu: &mu}, nil))
	p := &fakePurger{err: fmt.Errorf("boom")}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { purgeSessions(ctx, p, logger); close(done) }()

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return bytes.Contains(logs.Bytes(), []byte("boom"))
	}, time.Second, 5*time.Millisecond)
	cancel()
	<-done
}

type lockedWriter struct {
	w  io.Writer
	mu *sync.Mutex
}

func (l *lockedWriter) Write(b []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(b)
}
