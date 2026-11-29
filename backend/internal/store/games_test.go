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

func preset(t *testing.T, d game.Difficulty) game.Preset {
	t.Helper()
	p, err := game.Lookup(d)
	require.NoError(t, err)
	return p
}

func newGame(t *testing.T, s *Store, userID int64, d game.Difficulty) *game.Game {
	t.Helper()
	g := game.New(userID, preset(t, d), game.Code{0, 1, 2, 3, 4}[:preset(t, d).Pegs], t0)
	require.NoError(t, s.CreateGame(context.Background(), g))
	return g
}

// play applies a guess and saves the result.
func play(t *testing.T, s *Store, g *game.Game, code game.Code, at time.Time) {
	t.Helper()
	prev := len(g.Turns)
	_, err := g.Guess(code, at)
	require.NoError(t, err)
	require.NoError(t, s.SaveGame(context.Background(), g, prev, at))
}

func TestCreateAndLoadGame(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")

	g := newGame(t, s, u.ID, game.Classic)
	assert.Positive(t, g.ID)

	loaded, err := s.Game(ctx, u.ID, g.ID)
	require.NoError(t, err)
	assert.Equal(t, g.Secret, loaded.Secret)
	assert.Equal(t, game.InProgress, loaded.Status)
	assert.Equal(t, game.Classic, loaded.Preset.Difficulty)
	assert.True(t, loaded.StartedAt.Equal(t0))
	assert.True(t, loaded.FinishedAt.IsZero())
	assert.True(t, loaded.Timing.ResumedAt.Equal(t0))
	assert.Empty(t, loaded.Turns)
}

func TestGameOwnership(t *testing.T) {
	s := newStore(t)
	alice := mustUser(t, s, "alice")
	bob := mustUser(t, s, "bob")
	g := newGame(t, s, alice.ID, game.Classic)

	_, err := s.Game(context.Background(), bob.ID, g.ID)
	require.ErrorIs(t, err, ErrNotFound)
}

func TestOneUnfinishedGamePerDifficulty(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")
	first := newGame(t, s, u.ID, game.Classic)

	dup := game.New(u.ID, preset(t, game.Classic), game.Code{0, 0, 0, 0}, t0)
	require.ErrorIs(t, s.CreateGame(ctx, dup), ErrUnfinishedExists)

	// Other difficulties are independent.
	newGame(t, s, u.ID, game.Hard)

	id, err := s.UnfinishedGameID(ctx, u.ID, game.Classic)
	require.NoError(t, err)
	assert.Equal(t, first.ID, id)

	// Finishing the game frees the slot.
	require.NoError(t, first.Forfeit(t0.Add(time.Minute)))
	require.NoError(t, s.SaveGame(ctx, first, 0, t0.Add(time.Minute)))
	_, err = s.UnfinishedGameID(ctx, u.ID, game.Classic)
	require.ErrorIs(t, err, ErrNotFound)
	require.NoError(t, s.CreateGame(ctx, dup))
}

func TestSaveGamePersistsTurnsAndTiming(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")
	g := newGame(t, s, u.ID, game.Classic)

	play(t, s, g, game.Code{3, 2, 1, 0}, t0.Add(10*time.Second))
	require.NoError(t, g.Pause(t0.Add(20*time.Second)))
	require.NoError(t, s.SaveGame(ctx, g, 1, t0.Add(20*time.Second)))

	loaded, err := s.Game(ctx, u.ID, g.ID)
	require.NoError(t, err)
	assert.Equal(t, game.Paused, loaded.Status)
	assert.Equal(t, 20*time.Second, loaded.Timing.Elapsed)
	assert.False(t, loaded.Timing.Running())
	require.Len(t, loaded.Turns, 1)
	assert.Equal(t, game.Code{3, 2, 1, 0}, loaded.Turns[0].Code)
	assert.Equal(t, game.Feedback{Black: 0, White: 4}, loaded.Turns[0].Feedback)

	require.NoError(t, loaded.Resume(t0.Add(time.Hour)))
	play(t, s, loaded, game.Code{0, 1, 2, 3}, t0.Add(time.Hour+5*time.Second))

	final, err := s.Game(ctx, u.ID, g.ID)
	require.NoError(t, err)
	assert.Equal(t, game.Won, final.Status)
	assert.Equal(t, 25*time.Second, final.Timing.Elapsed)
	assert.True(t, final.FinishedAt.Equal(t0.Add(time.Hour+5*time.Second)))
	assert.Len(t, final.Turns, 2)
}

func TestSaveGameConflict(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")
	g := newGame(t, s, u.ID, game.Classic)

	a, err := s.Game(ctx, u.ID, g.ID)
	require.NoError(t, err)
	b, err := s.Game(ctx, u.ID, g.ID)
	require.NoError(t, err)

	play(t, s, a, game.Code{5, 5, 5, 5}, t0.Add(time.Second))

	_, err = b.Guess(game.Code{4, 4, 4, 4}, t0.Add(2*time.Second))
	require.NoError(t, err)
	require.ErrorIs(t, s.SaveGame(ctx, b, 0, t0.Add(2*time.Second)), ErrConflict)

	final, err := s.Game(ctx, u.ID, g.ID)
	require.NoError(t, err)
	assert.Len(t, final.Turns, 1, "losing writer must be rolled back")
}

func TestSaveGameDuplicateTurnRollsBack(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")
	g := newGame(t, s, u.ID, game.Classic)
	play(t, s, g, game.Code{5, 5, 5, 5}, t0.Add(time.Second))

	// Force guess_count back so the UPDATE matches but the turn insert
	// collides with the existing (game_id, idx) primary key.
	_, err := s.db.ExecContext(ctx, `UPDATE games SET guess_count = 0 WHERE id = ?`, g.ID)
	require.NoError(t, err)
	require.Error(t, s.SaveGame(ctx, g, 0, t0.Add(2*time.Second)))
}

func TestCorruptGameRows(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")

	bad := newGame(t, s, u.ID, game.Classic)
	_, err := s.db.ExecContext(ctx, `UPDATE games SET difficulty = 'nope' WHERE id = ?`, bad.ID)
	require.NoError(t, err)
	_, err = s.Game(ctx, u.ID, bad.ID)
	require.ErrorIs(t, err, game.ErrUnknownDifficulty)

	bad2 := newGame(t, s, u.ID, game.Hard)
	_, err = s.db.ExecContext(ctx, `UPDATE games SET secret = 'x' WHERE id = ?`, bad2.ID)
	require.NoError(t, err)
	_, err = s.Game(ctx, u.ID, bad2.ID)
	require.ErrorIs(t, err, game.ErrMalformedCode)

	good := newGame(t, s, u.ID, game.Easy)
	play(t, s, good, game.Code{5, 4, 3, 2}, t0.Add(time.Second))
	_, err = s.db.ExecContext(ctx, `UPDATE guesses SET colours = '' WHERE game_id = ?`, good.ID)
	require.NoError(t, err)
	_, err = s.Game(ctx, u.ID, good.ID)
	require.ErrorIs(t, err, game.ErrMalformedCode)
}

func TestListUnfinished(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")
	other := mustUser(t, s, "bob")

	classic := newGame(t, s, u.ID, game.Classic)
	hard := newGame(t, s, u.ID, game.Hard)
	newGame(t, s, other.ID, game.Classic)

	play(t, s, hard, game.Code{7, 7, 7, 7, 7}, t0.Add(time.Minute))
	easy := newGame(t, s, u.ID, game.Easy)
	require.NoError(t, easy.Forfeit(t0.Add(time.Second)))
	require.NoError(t, s.SaveGame(ctx, easy, 0, t0.Add(time.Second)))

	list, err := s.ListUnfinished(ctx, u.ID)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, hard.ID, list[0].ID, "most recently played first")
	assert.Equal(t, 1, list[0].GuessCount)
	assert.Equal(t, game.Hard, list[0].Difficulty)
	assert.Equal(t, game.InProgress, list[0].Status)
	assert.Equal(t, classic.ID, list[1].ID)
}

func TestListFinishedPagination(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "alice")

	var ids []int64
	for i := range 3 {
		g := newGame(t, s, u.ID, game.Classic)
		at := t0.Add(time.Duration(i+1) * time.Minute)
		play(t, s, g, game.Code{0, 1, 2, 3}, at)
		ids = append(ids, g.ID)
	}
	newGame(t, s, u.ID, game.Classic) // unfinished: excluded

	page1, total, err := s.ListFinished(ctx, u.ID, 2, 0)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	require.Len(t, page1, 2)
	assert.Equal(t, ids[2], page1[0].ID, "newest first")
	assert.Equal(t, game.Won, page1[0].Status)
	assert.False(t, page1[0].FinishedAt.IsZero())

	page2, _, err := s.ListFinished(ctx, u.ID, 2, 2)
	require.NoError(t, err)
	require.Len(t, page2, 1)
	assert.Equal(t, ids[0], page2[0].ID)

	empty, total, err := s.ListFinished(ctx, 9999, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 0, total)
	assert.NotNil(t, empty)
	assert.Empty(t, empty)
}
