// SPDX-License-Identifier: GPL-3.0-or-later

package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndFindUser(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)

	u := mustUser(t, s, "Alice")
	assert.Positive(t, u.ID)
	assert.Equal(t, "Alice", u.Username)
	assert.Equal(t, "hash-Alice", u.PasswordHash)
	assert.True(t, u.CreatedAt.Equal(t0))

	got, err := s.UserByUsername(ctx, "alice") // case-insensitive
	require.NoError(t, err)
	assert.Equal(t, u, got)

	_, err = s.UserByUsername(ctx, "nobody")
	require.ErrorIs(t, err, ErrNotFound)
}

func TestCreateUserDuplicate(t *testing.T) {
	s := newStore(t)
	mustUser(t, s, "bob")
	_, err := s.CreateUser(context.Background(), "BOB", "x", t0)
	require.ErrorIs(t, err, ErrUsernameTaken)
}

func TestSessions(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "carol")

	require.NoError(t, s.CreateSession(ctx, "tok", u.ID, t0, t0.Add(time.Hour)))

	got, err := s.UserBySession(ctx, "tok", t0.Add(time.Minute))
	require.NoError(t, err)
	assert.Equal(t, u.ID, got.ID)

	_, err = s.UserBySession(ctx, "tok", t0.Add(2*time.Hour))
	require.ErrorIs(t, err, ErrNotFound, "expired session")

	_, err = s.UserBySession(ctx, "other", t0)
	require.ErrorIs(t, err, ErrNotFound, "unknown session")

	require.NoError(t, s.DeleteSession(ctx, "tok"))
	_, err = s.UserBySession(ctx, "tok", t0)
	require.ErrorIs(t, err, ErrNotFound, "deleted session")
	require.NoError(t, s.DeleteSession(ctx, "tok"), "deleting twice is fine")
}

func TestPurgeExpiredSessions(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	u := mustUser(t, s, "dave")
	require.NoError(t, s.CreateSession(ctx, "old", u.ID, t0, t0.Add(time.Minute)))
	require.NoError(t, s.CreateSession(ctx, "new", u.ID, t0, t0.Add(time.Hour)))

	require.NoError(t, s.PurgeExpiredSessions(ctx, t0.Add(30*time.Minute)))

	var n int
	require.NoError(t, s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&n))
	assert.Equal(t, 1, n)
}

func TestCreateSessionForMissingUser(t *testing.T) {
	err := newStore(t).CreateSession(context.Background(), "tok", 999, t0, t0.Add(time.Hour))
	require.Error(t, err, "foreign key must be enforced")
}
