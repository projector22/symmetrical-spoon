// SPDX-License-Identifier: GPL-3.0-or-later

package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
)

// Summary is a game without its secret or turns, for listings.
type Summary struct {
	ID         int64
	Difficulty game.Difficulty
	Status     game.Status
	GuessCount int
	StartedAt  time.Time
	FinishedAt time.Time
	Timing     game.Timing
}

const (
	gameColumns    = `id, user_id, difficulty, secret, status, started_at, finished_at, elapsed_ms, resumed_at, last_seen_at`
	summaryColumns = `id, difficulty, status, guess_count, started_at, finished_at, elapsed_ms, resumed_at, last_seen_at`
	unfinishedSQL  = `status IN ('in_progress', 'paused')`
	finishedSQL    = `status IN ('won', 'lost', 'forfeited')`
)

type scanner interface{ Scan(...any) error }

// timingCols receives the timing columns shared by games and summaries.
type timingCols struct {
	elapsedMS int64
	resumedAt sql.NullInt64
	lastSeen  int64
}

func (c timingCols) timing() game.Timing {
	return game.Timing{
		Elapsed:   time.Duration(c.elapsedMS) * time.Millisecond,
		ResumedAt: fromNullMS(c.resumedAt),
		LastSeen:  fromMS(c.lastSeen),
	}
}

func scanGame(sc scanner) (*game.Game, error) {
	var (
		g          game.Game
		difficulty string
		secret     string
		status     string
		started    int64
		finished   sql.NullInt64
		tc         timingCols
	)
	err := sc.Scan(&g.ID, &g.UserID, &difficulty, &secret, &status, &started, &finished,
		&tc.elapsedMS, &tc.resumedAt, &tc.lastSeen)
	if err != nil {
		return nil, notFound(err)
	}
	if g.Preset, err = game.Lookup(game.Difficulty(difficulty)); err != nil {
		return nil, fmt.Errorf("game %d: %w", g.ID, err)
	}
	if g.Secret, err = game.ParseCode(secret); err != nil {
		return nil, fmt.Errorf("game %d: %w", g.ID, err)
	}
	g.Status = game.Status(status)
	g.StartedAt = fromMS(started)
	g.FinishedAt = fromNullMS(finished)
	g.Timing = tc.timing()
	return &g, nil
}

func scanSummary(sc scanner) (Summary, error) {
	var (
		s          Summary
		difficulty string
		status     string
		started    int64
		finished   sql.NullInt64
		tc         timingCols
	)
	if err := sc.Scan(&s.ID, &difficulty, &status, &s.GuessCount, &started, &finished,
		&tc.elapsedMS, &tc.resumedAt, &tc.lastSeen); err != nil {
		return Summary{}, err
	}
	s.Difficulty = game.Difficulty(difficulty)
	s.Status = game.Status(status)
	s.StartedAt = fromMS(started)
	s.FinishedAt = fromNullMS(finished)
	s.Timing = tc.timing()
	return s, nil
}

// CreateGame inserts a new game (which must have no turns) and sets g.ID.
func (s *Store) CreateGame(ctx context.Context, g *game.Game) error {
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO games (user_id, difficulty, secret, status, guess_count, started_at, finished_at,
		                    elapsed_ms, resumed_at, last_seen_at)
		 VALUES (?, ?, ?, ?, 0, ?, ?, ?, ?, ?)
		 RETURNING id`,
		g.UserID, string(g.Preset.Difficulty), g.Secret.String(), string(g.Status),
		toMS(g.StartedAt), toNullMS(g.FinishedAt),
		g.Timing.Elapsed.Milliseconds(), toNullMS(g.Timing.ResumedAt), toMS(g.Timing.LastSeen),
	).Scan(&g.ID)
	if isUniqueViolation(err) {
		return ErrUnfinishedExists
	}
	if err != nil {
		return fmt.Errorf("create game: %w", err)
	}
	return nil
}

// Game loads a game and its turns. Games belonging to another user are
// reported as ErrNotFound so their existence is not revealed.
func (s *Store) Game(ctx context.Context, userID, gameID int64) (*game.Game, error) {
	g, err := scanGame(s.db.QueryRowContext(ctx,
		`SELECT `+gameColumns+` FROM games WHERE id = ? AND user_id = ?`, gameID, userID))
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT colours, black, white FROM guesses WHERE game_id = ? ORDER BY idx`, gameID)
	if err != nil {
		return nil, fmt.Errorf("load turns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			colours string
			t       game.Turn
		)
		if err := rows.Scan(&colours, &t.Feedback.Black, &t.Feedback.White); err != nil {
			return nil, fmt.Errorf("scan turn: %w", err)
		}
		if t.Code, err = game.ParseCode(colours); err != nil {
			return nil, fmt.Errorf("game %d turn: %w", gameID, err)
		}
		g.Turns = append(g.Turns, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load turns: %w", err)
	}
	return g, nil
}

// UnfinishedGameID returns the id of the user's saved game for a difficulty.
func (s *Store) UnfinishedGameID(ctx context.Context, userID int64, d game.Difficulty) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM games WHERE user_id = ? AND difficulty = ? AND `+unfinishedSQL,
		userID, string(d)).Scan(&id)
	return id, notFound(err)
}

// SaveGame persists a game's state and appends any turns after the first
// prevTurns. It fails with ErrConflict if another writer added a turn since
// the game was loaded.
func (s *Store) SaveGame(ctx context.Context, g *game.Game, prevTurns int, now time.Time) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	res, err := tx.ExecContext(ctx,
		`UPDATE games
		    SET status = ?, guess_count = ?, finished_at = ?, elapsed_ms = ?, resumed_at = ?, last_seen_at = ?
		  WHERE id = ? AND user_id = ? AND guess_count = ?`,
		string(g.Status), len(g.Turns), toNullMS(g.FinishedAt),
		g.Timing.Elapsed.Milliseconds(), toNullMS(g.Timing.ResumedAt), toMS(g.Timing.LastSeen),
		g.ID, g.UserID, prevTurns)
	if err != nil {
		return fmt.Errorf("update game: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrConflict
	}
	for i := prevTurns; i < len(g.Turns); i++ {
		t := g.Turns[i]
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO guesses (game_id, idx, colours, black, white, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
			g.ID, i, t.Code.String(), t.Feedback.Black, t.Feedback.White, toMS(now)); err != nil {
			return fmt.Errorf("insert turn: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// ListUnfinished returns the user's saved games, most recently played first.
func (s *Store) ListUnfinished(ctx context.Context, userID int64) ([]Summary, error) {
	return s.listSummaries(ctx,
		`SELECT `+summaryColumns+` FROM games WHERE user_id = ? AND `+unfinishedSQL+`
		 ORDER BY last_seen_at DESC, id DESC`, userID)
}

// ListFinished returns a page of the user's finished games, newest first,
// and the total number of finished games.
func (s *Store) ListFinished(ctx context.Context, userID int64, limit, offset int) ([]Summary, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM games WHERE user_id = ? AND `+finishedSQL, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count history: %w", err)
	}
	items, err := s.listSummaries(ctx,
		`SELECT `+summaryColumns+` FROM games WHERE user_id = ? AND `+finishedSQL+`
		 ORDER BY finished_at DESC, id DESC LIMIT ? OFFSET ?`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *Store) listSummaries(ctx context.Context, query string, args ...any) ([]Summary, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Summary{}
	for rows.Next() {
		sum, err := scanSummary(rows)
		if err != nil {
			return nil, fmt.Errorf("scan game: %w", err)
		}
		out = append(out, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}
	return out, nil
}
