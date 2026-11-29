// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
)

func TestCreateGame(t *testing.T) {
	c := newEnv(t).client()
	c.signup("alice")

	g := c.newGame(game.Hard)
	assert.Positive(t, g.ID)
	assert.Equal(t, game.InProgress, g.Status)
	assert.Equal(t, game.Hard, g.Preset.Difficulty)
	assert.Equal(t, 5, g.Preset.Pegs)
	assert.True(t, g.Running)
	assert.Nil(t, g.Secret, "secret must stay hidden")
	assert.NotNil(t, g.Turns)
	assert.Empty(t, g.Turns)
	assert.Nil(t, g.FinishedAt)
	assert.True(t, g.StartedAt.Equal(t0))
}

func TestCreateGameValidation(t *testing.T) {
	c := newEnv(t).client()
	c.signup("alice")
	c.errorOf(http.MethodPost, "/api/games", createGameRequest{Difficulty: "extreme"}, http.StatusBadRequest)
	c.errorOf(http.MethodPost, "/api/games", "{", http.StatusBadRequest)
}

func TestCreateGameWhileSaved(t *testing.T) {
	c := newEnv(t).client()
	c.signup("alice")
	saved := c.newGame(game.Classic)

	eb := c.errorOf(http.MethodPost, "/api/games", createGameRequest{Difficulty: game.Classic}, http.StatusConflict)
	assert.Equal(t, saved.ID, eb.GameID)

	c.newGame(game.Easy) // other difficulties are independent

	c.action(saved.ID, "forfeit")
	c.newGame(game.Classic) // slot freed
}

func TestWinFlow(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	u := c.signup("alice")
	g := c.newGame(game.Classic)
	secret := e.secret(u.ID, g.ID)

	e.clock.Advance(20 * time.Second)
	after := c.guess(g.ID, wrongGuess(g.Preset, secret))
	require.Len(t, after.Turns, 1)
	assert.Less(t, after.Turns[0].Black, 4)
	assert.Equal(t, game.InProgress, after.Status)
	assert.Nil(t, after.Secret)

	e.clock.Advance(10 * time.Second)
	won := c.guess(g.ID, secret)
	assert.Equal(t, game.Won, won.Status)
	assert.Equal(t, 4, won.Turns[1].Black)
	assert.Equal(t, secret, won.Secret)
	assert.Equal(t, int64(30_000), won.ElapsedMS)
	assert.False(t, won.Running)
	require.NotNil(t, won.FinishedAt)

	// Time no longer accrues and further guesses are rejected.
	e.clock.Advance(time.Hour)
	var reloaded gameDTO
	c.call(http.MethodGet, gamePath(g.ID, ""), nil, http.StatusOK, &reloaded)
	assert.Equal(t, int64(30_000), reloaded.ElapsedMS)
	c.errorOf(http.MethodPost, gamePath(g.ID, "guesses"), guessRequest{Colours: secret}, http.StatusConflict)
}

func TestLoseFlow(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	u := c.signup("alice")
	g := c.newGame(game.Easy)
	wrong := wrongGuess(g.Preset, e.secret(u.ID, g.ID))

	var last gameDTO
	for range g.Preset.MaxGuesses {
		last = c.guess(g.ID, wrong)
	}
	assert.Equal(t, game.Lost, last.Status)
	assert.NotNil(t, last.Secret)
	assert.Len(t, last.Turns, g.Preset.MaxGuesses)
}

func TestInvalidGuesses(t *testing.T) {
	c := newEnv(t).client()
	c.signup("alice")
	g := c.newGame(game.Easy)

	c.errorOf(http.MethodPost, gamePath(g.ID, "guesses"), guessRequest{Colours: []int{0, 1}}, http.StatusUnprocessableEntity)
	c.errorOf(http.MethodPost, gamePath(g.ID, "guesses"), guessRequest{Colours: []int{0, 1, 2, 9}}, http.StatusUnprocessableEntity)
	c.errorOf(http.MethodPost, gamePath(g.ID, "guesses"), guessRequest{Colours: []int{0, 0, 1, 2}}, http.StatusUnprocessableEntity)
	c.errorOf(http.MethodPost, gamePath(g.ID, "guesses"), "[]", http.StatusBadRequest)
}

func TestSaveAndResumeExcludesPausedTime(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	u := c.signup("alice")
	g := c.newGame(game.Classic)
	secret := e.secret(u.ID, g.ID)

	e.clock.Advance(40 * time.Second)
	paused := c.action(g.ID, "pause")
	assert.Equal(t, game.Paused, paused.Status)
	assert.False(t, paused.Running)
	assert.Equal(t, int64(40_000), paused.ElapsedMS)

	// A duplicate beacon is harmless.
	c.action(g.ID, "pause")

	// Guessing while paused is refused.
	c.errorOf(http.MethodPost, gamePath(g.ID, "guesses"), guessRequest{Colours: secret}, http.StatusConflict)

	// The saved game is listed with its frozen time.
	e.clock.Advance(3 * 24 * time.Hour)
	var saved []summaryDTO
	c.call(http.MethodGet, "/api/games/unfinished", nil, http.StatusOK, &saved)
	require.Len(t, saved, 1)
	assert.Equal(t, g.ID, saved[0].ID)
	assert.Equal(t, game.Paused, saved[0].Status)
	assert.Equal(t, int64(40_000), saved[0].ElapsedMS)
	assert.Nil(t, saved[0].FinishedAt)

	resumed := c.action(g.ID, "resume")
	assert.Equal(t, game.InProgress, resumed.Status)
	assert.True(t, resumed.Running)

	e.clock.Advance(5 * time.Second)
	won := c.guess(g.ID, secret)
	assert.Equal(t, game.Won, won.Status)
	assert.Equal(t, int64(45_000), won.ElapsedMS)
}

func TestHeartbeatAndStaleCap(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	u := c.signup("alice")
	g := c.newGame(game.Classic)
	secret := e.secret(u.ID, g.ID)

	// Heartbeats keep the clock counting.
	e.clock.Advance(30 * time.Second)
	hb := c.action(g.ID, "heartbeat")
	assert.Equal(t, int64(30_000), hb.ElapsedMS)

	// The tab dies without pausing; ten minutes pass with no heartbeat.
	e.clock.Advance(10 * time.Minute)
	var stale gameDTO
	c.call(http.MethodGet, gamePath(g.ID, ""), nil, http.StatusOK, &stale)
	assert.Equal(t, int64(30_000), stale.ElapsedMS, "idle time after the last heartbeat is not counted")

	c.action(g.ID, "resume")
	e.clock.Advance(15 * time.Second)
	won := c.guess(g.ID, secret)
	assert.Equal(t, int64(45_000), won.ElapsedMS)
}

func TestForfeit(t *testing.T) {
	c := newEnv(t).client()
	c.signup("alice")
	g := c.newGame(game.Classic)

	f := c.action(g.ID, "forfeit")
	assert.Equal(t, game.Forfeited, f.Status)
	assert.NotNil(t, f.Secret)

	for _, action := range []string{"pause", "resume", "heartbeat", "forfeit"} {
		c.errorOf(http.MethodPost, gamePath(g.ID, action), nil, http.StatusConflict)
	}
}

func TestGameAccess(t *testing.T) {
	e := newEnv(t)
	alice := e.client()
	alice.signup("alice")
	g := alice.newGame(game.Classic)

	bob := e.client()
	bob.signup("bob")
	bob.errorOf(http.MethodGet, gamePath(g.ID, ""), nil, http.StatusNotFound)
	bob.errorOf(http.MethodPost, gamePath(g.ID, "forfeit"), nil, http.StatusNotFound)

	alice.errorOf(http.MethodGet, "/api/games/abc", nil, http.StatusNotFound)
	alice.errorOf(http.MethodGet, "/api/games/0", nil, http.StatusNotFound)
	alice.errorOf(http.MethodGet, "/api/games/9999", nil, http.StatusNotFound)
	alice.errorOf(http.MethodPost, "/api/games/9999/pause", nil, http.StatusNotFound)
}
