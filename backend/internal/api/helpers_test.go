// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/projector22/symmetrical-spoon/backend/internal/auth"
	"github.com/projector22/symmetrical-spoon/backend/internal/game"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
)

var t0 = time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

// clock is a controllable time source.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type env struct {
	t      *testing.T
	store  *store.Store
	faults *faultStore
	clock  *clock
	server *httptest.Server
}

// newEnv starts an API server backed by a fresh SQLite database. Options
// may be adjusted by the mutators before the server is built.
func newEnv(t *testing.T, mutators ...func(*Options)) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "api.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	hasher, err := auth.NewHasher(bcrypt.MinCost)
	require.NoError(t, err)

	e := &env{t: t, store: st, faults: &faultStore{Store: st, fail: map[string]error{}}, clock: &clock{now: t0}}
	opts := Options{
		Store:         e.faults,
		Hasher:        hasher,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:           e.clock.Now,
		AllowSignup:   true,
		SessionTTL:    720 * time.Hour,
		AuthRateLimit: 1000,
	}
	for _, m := range mutators {
		m(&opts)
	}
	e.server = httptest.NewServer(New(opts))
	t.Cleanup(e.server.Close)
	return e
}

type client struct {
	e    *env
	http *http.Client
}

func (e *env) client() *client {
	jar, err := cookiejar.New(nil)
	require.NoError(e.t, err)
	return &client{e: e, http: &http.Client{Jar: jar}}
}

// do sends a request with an optional JSON body and returns the response
// with its body fully read.
func (c *client) do(method, path string, body any) (*http.Response, []byte) {
	c.e.t.Helper()
	var rdr io.Reader = http.NoBody
	switch b := body.(type) {
	case nil:
	case string:
		rdr = bytes.NewBufferString(b)
	default:
		raw, err := json.Marshal(b)
		require.NoError(c.e.t, err)
		rdr = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, c.e.server.URL+path, rdr)
	require.NoError(c.e.t, err)
	resp, err := c.http.Do(req)
	require.NoError(c.e.t, err)
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	require.NoError(c.e.t, err)
	return resp, data
}

// call sends a request, asserts the status and decodes the JSON body into out
// (if out is non-nil).
func (c *client) call(method, path string, body any, wantStatus int, out any) {
	c.e.t.Helper()
	resp, data := c.do(method, path, body)
	require.Equal(c.e.t, wantStatus, resp.StatusCode, "%s %s: %s", method, path, data)
	if out != nil {
		require.NoError(c.e.t, json.Unmarshal(data, out), string(data))
	}
}

// errorOf sends a request, asserts the status and returns the error message.
func (c *client) errorOf(method, path string, body any, wantStatus int) errorBody {
	c.e.t.Helper()
	var eb errorBody
	c.call(method, path, body, wantStatus, &eb)
	return eb
}

func (c *client) signup(name string) userDTO {
	c.e.t.Helper()
	var u userDTO
	c.call(http.MethodPost, "/api/auth/signup", credentialsRequest{Username: name, Password: "password123"}, http.StatusCreated, &u)
	return u
}

func (c *client) newGame(d game.Difficulty) gameDTO {
	c.e.t.Helper()
	var g gameDTO
	c.call(http.MethodPost, "/api/games", createGameRequest{Difficulty: d}, http.StatusCreated, &g)
	return g
}

func (c *client) guess(id int64, code []int) gameDTO {
	c.e.t.Helper()
	var g gameDTO
	c.call(http.MethodPost, gamePath(id, "guesses"), guessRequest{Colours: code}, http.StatusOK, &g)
	return g
}

func (c *client) action(id int64, action string) gameDTO {
	c.e.t.Helper()
	var g gameDTO
	c.call(http.MethodPost, gamePath(id, action), nil, http.StatusOK, &g)
	return g
}

func gamePath(id int64, action string) string {
	p := "/api/games/" + strconv.FormatInt(id, 10)
	if action != "" {
		p += "/" + action
	}
	return p
}

// secret reads a game's secret straight from the database.
func (e *env) secret(userID, gameID int64) []int {
	e.t.Helper()
	g, err := e.store.Game(context.Background(), userID, gameID)
	require.NoError(e.t, err)
	return g.Secret
}

// wrongGuess returns a valid guess that differs from secret in position 0.
func wrongGuess(p game.Preset, secret []int) []int {
	out := make([]int, p.Pegs)
	if p.AllowRepeats {
		for i := range out {
			out[i] = (secret[0] + 1) % p.Colours
		}
		return out
	}
	// Repeat-free: rotate the secret so every peg is misplaced.
	for i := range out {
		out[i] = secret[(i+1)%p.Pegs]
	}
	return out
}
