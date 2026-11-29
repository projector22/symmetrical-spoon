// SPDX-License-Identifier: GPL-3.0-or-later

package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
)

// Aggregate is the outcome summary over a set of finished games. Averages
// and bests consider won games only and are nil when there are no wins.
type Aggregate struct {
	Played     int
	Won        int
	AvgGuesses *float64
	AvgTime    *time.Duration
	BestTime   *time.Duration
}

// DifficultyStats is a user's aggregate for one difficulty.
type DifficultyStats struct {
	Difficulty game.Difficulty
	Aggregate
}

// LeaderboardRow is one player's aggregate on a leaderboard.
type LeaderboardRow struct {
	Username string
	Aggregate
}

// aggregateSQL selects played, won, avg guesses, avg ms, best ms.
const aggregateSQL = `
	COUNT(*),
	SUM(g.status = 'won'),
	AVG(CASE WHEN g.status = 'won' THEN g.guess_count END),
	AVG(CASE WHEN g.status = 'won' THEN g.elapsed_ms END),
	MIN(CASE WHEN g.status = 'won' THEN g.elapsed_ms END)`

type aggregateCols struct {
	played, won int
	avgGuesses  sql.NullFloat64
	avgMS       sql.NullFloat64
	bestMS      sql.NullInt64
}

func (c *aggregateCols) dest() []any {
	return []any{&c.played, &c.won, &c.avgGuesses, &c.avgMS, &c.bestMS}
}

func (c *aggregateCols) aggregate() Aggregate {
	a := Aggregate{Played: c.played, Won: c.won}
	if c.avgGuesses.Valid {
		v := c.avgGuesses.Float64
		a.AvgGuesses = &v
	}
	if c.avgMS.Valid {
		v := time.Duration(c.avgMS.Float64 * float64(time.Millisecond))
		a.AvgTime = &v
	}
	if c.bestMS.Valid {
		v := time.Duration(c.bestMS.Int64) * time.Millisecond
		a.BestTime = &v
	}
	return a
}

// UserStats returns the user's aggregates for each difficulty they have
// finished at least one game on. Unfinished games are excluded.
func (s *Store) UserStats(ctx context.Context, userID int64) ([]DifficultyStats, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT g.difficulty, `+aggregateSQL+`
		   FROM games g
		  WHERE g.user_id = ? AND g.`+finishedSQL+`
		  GROUP BY g.difficulty`, userID)
	if err != nil {
		return nil, fmt.Errorf("user stats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []DifficultyStats{}
	for rows.Next() {
		var (
			d  string
			ac aggregateCols
		)
		if err := rows.Scan(append([]any{&d}, ac.dest()...)...); err != nil {
			return nil, fmt.Errorf("scan stats: %w", err)
		}
		out = append(out, DifficultyStats{Difficulty: game.Difficulty(d), Aggregate: ac.aggregate()})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("user stats: %w", err)
	}
	return out, nil
}

// Leaderboard ranks players on a difficulty who have finished at least
// minGames games: most wins first, then fewest average guesses, then
// fastest average time.
func (s *Store) Leaderboard(ctx context.Context, d game.Difficulty, minGames, limit int) ([]LeaderboardRow, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT u.username, `+aggregateSQL+`
		   FROM games g JOIN users u ON u.id = g.user_id
		  WHERE g.difficulty = ? AND g.`+finishedSQL+`
		  GROUP BY g.user_id
		 HAVING COUNT(*) >= ?
		  ORDER BY 3 DESC, 4 ASC NULLS LAST, 5 ASC NULLS LAST, u.username COLLATE NOCASE
		  LIMIT ?`, string(d), minGames, limit)
	if err != nil {
		return nil, fmt.Errorf("leaderboard: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []LeaderboardRow{}
	for rows.Next() {
		var (
			r  LeaderboardRow
			ac aggregateCols
		)
		if err := rows.Scan(append([]any{&r.Username}, ac.dest()...)...); err != nil {
			return nil, fmt.Errorf("scan leaderboard: %w", err)
		}
		r.Aggregate = ac.aggregate()
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("leaderboard: %w", err)
	}
	return out, nil
}
