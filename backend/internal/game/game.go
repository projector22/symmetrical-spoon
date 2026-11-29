// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"errors"
	"time"
)

// Status is the lifecycle state of a game.
type Status string

// Game statuses. InProgress and Paused are unfinished; the rest are final.
const (
	InProgress Status = "in_progress"
	Paused     Status = "paused"
	Won        Status = "won"
	Lost       Status = "lost"
	Forfeited  Status = "forfeited"
)

// Finished reports whether the status is final.
func (s Status) Finished() bool {
	return s == Won || s == Lost || s == Forfeited
}

// State machine errors.
var (
	ErrFinished   = errors.New("game is already finished")
	ErrNotRunning = errors.New("game is paused; resume it first")
)

// Turn is one guess and the feedback it received.
type Turn struct {
	Code     Code     `json:"colours"`
	Feedback Feedback `json:"feedback"`
}

// Game is a single Mastermind game. The zero value is not usable; create
// games with New.
type Game struct {
	ID         int64
	UserID     int64
	Preset     Preset
	Secret     Code
	Status     Status
	Turns      []Turn
	StartedAt  time.Time
	FinishedAt time.Time
	Timing     Timing
}

// New starts a game with the clock running.
func New(userID int64, p Preset, secret Code, now time.Time) *Game {
	return &Game{
		UserID:    userID,
		Preset:    p,
		Secret:    secret,
		Status:    InProgress,
		StartedAt: now,
		Timing:    StartTiming(now),
	}
}

// Guess submits a guess, scores it and advances the game. The returned turn
// has been appended to g.Turns.
func (g *Game) Guess(code Code, now time.Time) (Turn, error) {
	if g.Status.Finished() {
		return Turn{}, ErrFinished
	}
	if g.Status != InProgress {
		return Turn{}, ErrNotRunning
	}
	if err := ValidateGuess(g.Preset, code); err != nil {
		return Turn{}, err
	}
	turn := Turn{Code: append(Code(nil), code...), Feedback: Score(g.Secret, code)}
	g.Turns = append(g.Turns, turn)
	g.Timing = g.Timing.Touch(now)

	switch {
	case turn.Feedback.Black == g.Preset.Pegs:
		g.finish(Won, now)
	case len(g.Turns) >= g.Preset.MaxGuesses:
		g.finish(Lost, now)
	}
	return turn, nil
}

// Pause stops the clock. Pausing an already paused game is a no-op so that
// duplicate "page hidden" beacons are harmless.
func (g *Game) Pause(now time.Time) error {
	if g.Status.Finished() {
		return ErrFinished
	}
	if g.Status == InProgress {
		g.Timing = g.Timing.Pause(now)
		g.Status = Paused
	}
	return nil
}

// Resume restarts the clock. Resuming a running game closes the current
// segment first, which drops any idle time after a missed heartbeat.
func (g *Game) Resume(now time.Time) error {
	if g.Status.Finished() {
		return ErrFinished
	}
	g.Timing = g.Timing.Resume(now)
	g.Status = InProgress
	return nil
}

// Heartbeat records that the player is still present.
func (g *Game) Heartbeat(now time.Time) error {
	if g.Status.Finished() {
		return ErrFinished
	}
	if g.Status == InProgress {
		g.Timing = g.Timing.Touch(now)
	}
	return nil
}

// Forfeit gives up the game. It counts as a loss in statistics.
func (g *Game) Forfeit(now time.Time) error {
	if g.Status.Finished() {
		return ErrFinished
	}
	g.finish(Forfeited, now)
	return nil
}

// Elapsed returns the active play time as of now.
func (g *Game) Elapsed(now time.Time) time.Duration {
	return g.Timing.Total(now)
}

func (g *Game) finish(s Status, now time.Time) {
	g.Timing = g.Timing.Pause(now)
	g.Status = s
	g.FinishedAt = now
}
