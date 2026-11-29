// SPDX-License-Identifier: GPL-3.0-or-later

package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
)

// winIn plays a classic game won on the nth guess, taking d of play time.
// d must stay within game.StaleAfter of the previous guess (at n-1 seconds),
// otherwise the idle-time cap would shorten the recorded duration.
func winIn(t *testing.T, s *Store, userID int64, n int, d time.Duration) {
	t.Helper()
	g := newGame(t, s, userID, game.Classic)
	for i := 1; i < n; i++ {
		play(t, s, g, game.Code{5, 5, 5, 5}, t0.Add(time.Duration(i)*time.Second))
	}
	play(t, s, g, game.Code{0, 1, 2, 3}, t0.Add(d))
	require.Equal(t, game.Won, g.Status)
}

func lose(t *testing.T, s *Store, userID int64) {
	t.Helper()
	g := newGame(t, s, userID, game.Classic)
	require.NoError(t, g.Forfeit(t0.Add(time.Minute)))
	require.NoError(t, s.SaveGame(context.Background(), g, 0, t0.Add(time.Minute)))
}

func TestUserStats(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")

	winIn(t, s, u.ID, 3, 60*time.Second)
	winIn(t, s, u.ID, 5, 80*time.Second)
	lose(t, s, u.ID)
	newGame(t, s, u.ID, game.Classic) // unfinished: excluded

	// A hard game that was lost: no wins, so averages are nil.
	h := newGame(t, s, u.ID, game.Hard)
	require.NoError(t, h.Forfeit(t0.Add(time.Second)))
	require.NoError(t, s.SaveGame(ctx, h, 0, t0.Add(time.Second)))

	stats, err := s.UserStats(ctx, u.ID)
	require.NoError(t, err)
	byDiff := map[game.Difficulty]DifficultyStats{}
	for _, st := range stats {
		byDiff[st.Difficulty] = st
	}
	require.Len(t, byDiff, 2)

	c := byDiff[game.Classic]
	assert.Equal(t, 3, c.Played)
	assert.Equal(t, 2, c.Won)
	require.NotNil(t, c.AvgGuesses)
	assert.InDelta(t, 4.0, *c.AvgGuesses, 0.001)
	require.NotNil(t, c.AvgTime)
	assert.Equal(t, 70*time.Second, *c.AvgTime)
	require.NotNil(t, c.BestTime)
	assert.Equal(t, 60*time.Second, *c.BestTime)

	hs := byDiff[game.Hard]
	assert.Equal(t, 1, hs.Played)
	assert.Equal(t, 0, hs.Won)
	assert.Nil(t, hs.AvgGuesses)
	assert.Nil(t, hs.AvgTime)
	assert.Nil(t, hs.BestTime)
}

func TestLeaderboardOrdering(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	alice := mustUser(t, s, "alice")
	bob := mustUser(t, s, "bob")
	carol := mustUser(t, s, "carol")
	dave := mustUser(t, s, "dave")
	eve := mustUser(t, s, "eve")

	// alice: 2 wins, avg 4 guesses.
	winIn(t, s, alice.ID, 3, time.Minute)
	winIn(t, s, alice.ID, 5, time.Minute)
	// bob: 2 wins, avg 3 guesses -> beats alice on guesses.
	winIn(t, s, bob.ID, 3, 80*time.Second)
	winIn(t, s, bob.ID, 3, 80*time.Second)
	// carol: 2 wins, avg 3 guesses, faster than bob.
	winIn(t, s, carol.ID, 3, time.Minute)
	winIn(t, s, carol.ID, 3, time.Minute)
	// dave: 0 wins out of 2 -> last, nil averages.
	lose(t, s, dave.ID)
	lose(t, s, dave.ID)
	// eve: only 1 game -> below minimum.
	winIn(t, s, eve.ID, 1, time.Second)

	rows, err := s.Leaderboard(ctx, game.Classic, 2, 10)
	require.NoError(t, err)
	names := make([]string, len(rows))
	for i, r := range rows {
		names[i] = r.Username
	}
	assert.Equal(t, []string{"carol", "bob", "alice", "dave"}, names)
	assert.Nil(t, rows[3].AvgGuesses)
	assert.Equal(t, 2, rows[0].Played)

	limited, err := s.Leaderboard(ctx, game.Classic, 2, 1)
	require.NoError(t, err)
	assert.Len(t, limited, 1)

	none, err := s.Leaderboard(ctx, game.Hard, 1, 10)
	require.NoError(t, err)
	assert.Empty(t, none)
}
