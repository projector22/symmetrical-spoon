// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/projector22/symmetrical-spoon/backend/internal/auth"
	"github.com/projector22/symmetrical-spoon/backend/internal/game"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
)

var errInjected = errors.New("injected failure")

// faultStore wraps a real Store and fails selected methods on demand, so
// every server-error branch in the handlers can be exercised.
type faultStore struct {
	Store
	fail map[string]error
}

func (f *faultStore) Ping(ctx context.Context) error {
	if err := f.fail["Ping"]; err != nil {
		return err
	}
	return f.Store.Ping(ctx)
}

func (f *faultStore) CreateUser(ctx context.Context, u, h string, now time.Time) (store.User, error) {
	if err := f.fail["CreateUser"]; err != nil {
		return store.User{}, err
	}
	return f.Store.CreateUser(ctx, u, h, now)
}

func (f *faultStore) UserByUsername(ctx context.Context, u string) (store.User, error) {
	if err := f.fail["UserByUsername"]; err != nil {
		return store.User{}, err
	}
	return f.Store.UserByUsername(ctx, u)
}

func (f *faultStore) CreateSession(ctx context.Context, h string, id int64, now, exp time.Time) error {
	if err := f.fail["CreateSession"]; err != nil {
		return err
	}
	return f.Store.CreateSession(ctx, h, id, now, exp)
}

func (f *faultStore) UserBySession(ctx context.Context, h string, now time.Time) (store.User, error) {
	if err := f.fail["UserBySession"]; err != nil {
		return store.User{}, err
	}
	return f.Store.UserBySession(ctx, h, now)
}

func (f *faultStore) DeleteSession(ctx context.Context, h string) error {
	if err := f.fail["DeleteSession"]; err != nil {
		return err
	}
	return f.Store.DeleteSession(ctx, h)
}

func (f *faultStore) CreateGame(ctx context.Context, g *game.Game) error {
	if err := f.fail["CreateGame"]; err != nil {
		return err
	}
	return f.Store.CreateGame(ctx, g)
}

func (f *faultStore) Game(ctx context.Context, uid, gid int64) (*game.Game, error) {
	if err := f.fail["Game"]; err != nil {
		return nil, err
	}
	return f.Store.Game(ctx, uid, gid)
}

func (f *faultStore) UnfinishedGameID(ctx context.Context, uid int64, d game.Difficulty) (int64, error) {
	if err := f.fail["UnfinishedGameID"]; err != nil {
		return 0, err
	}
	return f.Store.UnfinishedGameID(ctx, uid, d)
}

func (f *faultStore) SaveGame(ctx context.Context, g *game.Game, prev int, now time.Time) error {
	if err := f.fail["SaveGame"]; err != nil {
		return err
	}
	return f.Store.SaveGame(ctx, g, prev, now)
}

func (f *faultStore) ListUnfinished(ctx context.Context, uid int64) ([]store.Summary, error) {
	if err := f.fail["ListUnfinished"]; err != nil {
		return nil, err
	}
	return f.Store.ListUnfinished(ctx, uid)
}

func (f *faultStore) ListFinished(ctx context.Context, uid int64, limit, offset int) ([]store.Summary, int, error) {
	if err := f.fail["ListFinished"]; err != nil {
		return nil, 0, err
	}
	return f.Store.ListFinished(ctx, uid, limit, offset)
}

func (f *faultStore) UserStats(ctx context.Context, uid int64) ([]store.DifficultyStats, error) {
	if err := f.fail["UserStats"]; err != nil {
		return nil, err
	}
	return f.Store.UserStats(ctx, uid)
}

func (f *faultStore) Leaderboard(ctx context.Context, d game.Difficulty, minGames, limit int) ([]store.LeaderboardRow, error) {
	if err := f.fail["Leaderboard"]; err != nil {
		return nil, err
	}
	return f.Store.Leaderboard(ctx, d, minGames, limit)
}

func TestStoreFailuresReturnServerErrors(t *testing.T) {
	creds := credentialsRequest{Username: "zed", Password: "password123"}
	tests := []struct {
		method, path string
		body         any
		fail         string
		err          error
		want         int
	}{
		{http.MethodGet, "/healthz", nil, "Ping", errInjected, http.StatusServiceUnavailable},
		{http.MethodGet, "/api/auth/me", nil, "UserBySession", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/auth/signup", creds, "CreateUser", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/auth/signup", creds, "CreateSession", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/auth/login", creds, "UserByUsername", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/auth/login", credentialsRequest{Username: "alice", Password: "password123"}, "CreateSession", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/auth/logout", nil, "DeleteSession", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/games", createGameRequest{Difficulty: game.Hard}, "UnfinishedGameID", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/games", createGameRequest{Difficulty: game.Hard}, "CreateGame", errInjected, http.StatusInternalServerError},
		{http.MethodGet, "/api/games/1", nil, "Game", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/games/1/pause", nil, "SaveGame", errInjected, http.StatusInternalServerError},
		{http.MethodPost, "/api/games/1/pause", nil, "SaveGame", store.ErrConflict, http.StatusConflict},
		{http.MethodGet, "/api/games/unfinished", nil, "ListUnfinished", errInjected, http.StatusInternalServerError},
		{http.MethodGet, "/api/me/history", nil, "ListFinished", errInjected, http.StatusInternalServerError},
		{http.MethodGet, "/api/me/stats", nil, "UserStats", errInjected, http.StatusInternalServerError},
		{http.MethodGet, "/api/leaderboard", nil, "Leaderboard", errInjected, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s %d", tt.fail, tt.path, tt.want), func(t *testing.T) {
			e := newEnv(t)
			c := e.client()
			c.signup("alice")
			c.newGame(game.Classic) // game id 1

			e.faults.fail[tt.fail] = tt.err
			resp, _ := c.do(tt.method, tt.path, tt.body)
			assert.Equal(t, tt.want, resp.StatusCode)
		})
	}
}

func TestHashFailureOnSignup(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.Hasher = &auth.Hasher{Cost: bcrypt.MaxCost + 1} })
	e.client().errorOf(http.MethodPost, "/api/auth/signup",
		credentialsRequest{Username: "alice", Password: "password123"}, http.StatusInternalServerError)
}

func TestGameErrorUnknownIsServerError(t *testing.T) {
	s := New(Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	rec := httptest.NewRecorder()
	s.gameError(rec, httptest.NewRequest(http.MethodGet, "/", nil), errInjected)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
