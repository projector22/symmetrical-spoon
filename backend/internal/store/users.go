// SPDX-License-Identifier: GPL-3.0-or-later

package store

import (
	"context"
	"fmt"
	"time"
)

// User is a registered player.
type User struct {
	ID           int64
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}

const (
	userColumns = `u.id, u.username, u.password_hash, u.created_at`
	// userColumnsUnqualified is userColumns without the alias, for RETURNING.
	userColumnsUnqualified = `id, username, password_hash, created_at`
)

func scanUser(sc interface{ Scan(...any) error }) (User, error) {
	var u User
	var created int64
	if err := sc.Scan(&u.ID, &u.Username, &u.PasswordHash, &created); err != nil {
		return User{}, notFound(err)
	}
	u.CreatedAt = fromMS(created)
	return u, nil
}

// CreateUser inserts a user. Usernames are unique case-insensitively.
func (s *Store) CreateUser(ctx context.Context, username, passwordHash string, now time.Time) (User, error) {
	row := s.db.QueryRowContext(ctx,
		`INSERT INTO users (username, password_hash, created_at) VALUES (?, ?, ?)
		 RETURNING `+userColumnsUnqualified,
		username, passwordHash, toMS(now))
	u, err := scanUser(row)
	if isUniqueViolation(err) {
		return User{}, ErrUsernameTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

// UserByUsername looks a user up case-insensitively.
func (s *Store) UserByUsername(ctx context.Context, username string) (User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+userColumns+` FROM users u WHERE u.username = ?`, username)
	return scanUser(row)
}
