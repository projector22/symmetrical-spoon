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

// winGame creates and wins a game of difficulty d in exactly two guesses
// taking 20s of play time.
func winGame(t *testing.T, e *env, c *client, userID int64, d game.Difficulty) {
	t.Helper()
	g := c.newGame(d)
	secret := e.secret(userID, g.ID)
	e.clock.Advance(10 * time.Second)
	c.guess(g.ID, wrongGuess(g.Preset, secret))
	e.clock.Advance(10 * time.Second)
	require.Equal(t, game.Won, c.guess(g.ID, secret).Status)
}

func forfeitGame(c *client, d game.Difficulty) {
	g := c.newGame(d)
	c.action(g.ID, "forfeit")
}

func TestHistory(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	u := c.signup("alice")

	winGame(t, e, c, u.ID, game.Classic)
	forfeitGame(c, game.Easy)
	winGame(t, e, c, u.ID, game.Hard)
	c.newGame(game.Classic) // unfinished: excluded

	var h historyDTO
	c.call(http.MethodGet, "/api/me/history?limit=2", nil, http.StatusOK, &h)
	assert.Equal(t, 3, h.Total)
	assert.Equal(t, 2, h.Limit)
	require.Len(t, h.Items, 2)
	assert.Equal(t, game.Hard, h.Items[0].Difficulty, "newest first")
	assert.Equal(t, game.Won, h.Items[0].Status)
	assert.Equal(t, 2, h.Items[0].GuessCount)
	assert.Equal(t, int64(20_000), h.Items[0].ElapsedMS)
	require.NotNil(t, h.Items[0].FinishedAt)

	c.call(http.MethodGet, "/api/me/history?limit=2&offset=2", nil, http.StatusOK, &h)
	require.Len(t, h.Items, 1)
	assert.Equal(t, game.Classic, h.Items[0].Difficulty)

	var empty historyDTO
	e.client().signup("bob")
	bob := e.client()
	bob.call(http.MethodPost, "/api/auth/login", credentialsRequest{Username: "bob", Password: "password123"}, http.StatusOK, nil)
	bob.call(http.MethodGet, "/api/me/history", nil, http.StatusOK, &empty)
	assert.Equal(t, defaultPageSize, empty.Limit)
	assert.NotNil(t, empty.Items)
	assert.Empty(t, empty.Items)
}

func TestHistoryValidation(t *testing.T) {
	c := newEnv(t).client()
	c.signup("alice")
	for _, q := range []string{"limit=0", "limit=101", "limit=x", "offset=-1", "offset=y"} {
		c.errorOf(http.MethodGet, "/api/me/history?"+q, nil, http.StatusBadRequest)
	}
}

func TestStats(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	u := c.signup("alice")
	winGame(t, e, c, u.ID, game.Classic)
	forfeitGame(c, game.Classic)

	var stats []statsDTO
	c.call(http.MethodGet, "/api/me/stats", nil, http.StatusOK, &stats)
	require.Len(t, stats, 3, "one entry per preset")

	assert.Equal(t, game.Easy, stats[0].Difficulty)
	assert.Zero(t, stats[0].Played)
	assert.Zero(t, stats[0].WinRate)
	assert.Nil(t, stats[0].AvgGuesses)
	assert.Nil(t, stats[0].BestMS)

	classic := stats[1]
	assert.Equal(t, game.Classic, classic.Difficulty)
	assert.Equal(t, 2, classic.Played)
	assert.Equal(t, 1, classic.Won)
	assert.Equal(t, 1, classic.Lost)
	assert.InDelta(t, 0.5, classic.WinRate, 1e-9)
	require.NotNil(t, classic.AvgGuesses)
	assert.InDelta(t, 2.0, *classic.AvgGuesses, 1e-9)
	require.NotNil(t, classic.AvgMS)
	assert.Equal(t, int64(20_000), *classic.AvgMS)
	require.NotNil(t, classic.BestMS)
	assert.Equal(t, int64(20_000), *classic.BestMS)
}

func TestLeaderboard(t *testing.T) {
	e := newEnv(t)

	alice := e.client()
	a := alice.signup("alice")
	for range 3 {
		winGame(t, e, alice, a.ID, game.Classic)
	}

	bob := e.client()
	b := bob.signup("bob")
	winGame(t, e, bob, b.ID, game.Classic)
	forfeitGame(bob, game.Classic)
	forfeitGame(bob, game.Classic)

	carol := e.client()
	cu := carol.signup("carol")
	winGame(t, e, carol, cu.ID, game.Classic) // only one game: not ranked

	var lb leaderboardDTO
	carol.call(http.MethodGet, "/api/leaderboard", nil, http.StatusOK, &lb)
	assert.Equal(t, game.Classic, lb.Difficulty, "classic is the default")
	assert.Equal(t, leaderboardMinGames, lb.MinGames)
	require.Len(t, lb.Rows, 2)
	assert.Equal(t, "alice", lb.Rows[0].Username)
	assert.Equal(t, 1, lb.Rows[0].Rank)
	assert.Equal(t, 3, lb.Rows[0].Won)
	assert.InDelta(t, 1.0, lb.Rows[0].WinRate, 1e-9)
	require.NotNil(t, lb.Rows[0].BestMS)
	assert.Equal(t, "bob", lb.Rows[1].Username)
	assert.Equal(t, 2, lb.Rows[1].Rank)

	carol.call(http.MethodGet, "/api/leaderboard?difficulty=hard", nil, http.StatusOK, &lb)
	assert.Equal(t, game.Hard, lb.Difficulty)
	assert.NotNil(t, lb.Rows)
	assert.Empty(t, lb.Rows)

	carol.errorOf(http.MethodGet, "/api/leaderboard?difficulty=silly", nil, http.StatusBadRequest)
}
