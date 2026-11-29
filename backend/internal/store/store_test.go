// SPDX-License-Identifier: GPL-3.0-or-later

package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
)

var t0 = time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// closedStore returns a store whose database is closed, so every query fails.
func closedStore(t *testing.T) *Store {
	t.Helper()
	s := newStore(t)
	require.NoError(t, s.Close())
	return s
}

func mustUser(t *testing.T, s *Store, name string) User {
	t.Helper()
	u, err := s.CreateUser(context.Background(), name, "hash-"+name, t0)
	require.NoError(t, err)
	return u
}

func TestOpenAndPing(t *testing.T) {
	s := newStore(t)
	require.NoError(t, s.Ping(context.Background()))
}

func TestOpenReopenIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "re.db")
	s1, err := Open(context.Background(), path)
	require.NoError(t, err)
	mustUser(t, s1, "alice")
	require.NoError(t, s1.Close())

	s2, err := Open(context.Background(), path)
	require.NoError(t, err)
	defer func() { _ = s2.Close() }()
	_, err = s2.UserByUsername(context.Background(), "alice")
	require.NoError(t, err)
}

func TestOpenFailsForMissingDirectory(t *testing.T) {
	_, err := Open(context.Background(), filepath.Join(t.TempDir(), "missing", "dir", "x.db"))
	require.Error(t, err)
}

func TestTimeHelpers(t *testing.T) {
	assert.False(t, toNullMS(time.Time{}).Valid)
	assert.True(t, fromNullMS(toNullMS(time.Time{})).IsZero())
	assert.True(t, fromNullMS(toNullMS(t0)).Equal(t0))
	assert.Equal(t, time.UTC, fromMS(toMS(t0)).Location())
}

func TestClosedStoreErrors(t *testing.T) {
	ctx := context.Background()
	s := closedStore(t)
	g := game.New(1, game.Presets()[0], game.Code{0, 1, 2, 3}, t0)

	_, err := s.CreateUser(ctx, "x", "y", t0)
	assert.Error(t, err, "CreateUser")
	assert.Error(t, s.CreateSession(ctx, "h", 1, t0, t0), "CreateSession")
	assert.Error(t, s.DeleteSession(ctx, "h"), "DeleteSession")
	assert.Error(t, s.PurgeExpiredSessions(ctx, t0), "PurgeExpiredSessions")
	assert.Error(t, s.CreateGame(ctx, g), "CreateGame")
	assert.Error(t, s.SaveGame(ctx, g, 0, t0), "SaveGame")
	_, err = s.ListUnfinished(ctx, 1)
	assert.Error(t, err, "ListUnfinished")
	_, _, err = s.ListFinished(ctx, 1, 10, 0)
	assert.Error(t, err, "ListFinished")
	_, err = s.UserStats(ctx, 1)
	assert.Error(t, err, "UserStats")
	_, err = s.Leaderboard(ctx, game.Classic, 1, 10)
	assert.Error(t, err, "Leaderboard")
}
