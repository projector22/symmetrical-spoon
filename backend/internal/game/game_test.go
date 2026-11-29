// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"errors"
	"testing"
	"time"
)

func newClassic(t *testing.T, secret Code) *Game {
	t.Helper()
	p, err := Lookup(Classic)
	if err != nil {
		t.Fatal(err)
	}
	return New(7, p, secret, t0)
}

func TestNewGame(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	if g.Status != InProgress || g.UserID != 7 || !g.StartedAt.Equal(t0) || !g.Timing.Running() {
		t.Fatalf("unexpected new game: %+v", g)
	}
}

func TestGuessWin(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	turn, err := g.Guess(Code{0, 2, 1, 3}, at(10*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if turn.Feedback != (Feedback{2, 2}) || g.Status != InProgress {
		t.Fatalf("turn = %+v, status = %s", turn, g.Status)
	}
	if _, err := g.Guess(Code{0, 1, 2, 3}, at(25*time.Second)); err != nil {
		t.Fatal(err)
	}
	if g.Status != Won {
		t.Fatalf("status = %s, want won", g.Status)
	}
	if !g.FinishedAt.Equal(at(25 * time.Second)) {
		t.Fatalf("FinishedAt = %v", g.FinishedAt)
	}
	if got := g.Elapsed(at(time.Hour)); got != 25*time.Second {
		t.Fatalf("Elapsed = %v, want 25s (frozen at finish)", got)
	}
	if len(g.Turns) != 2 {
		t.Fatalf("turns = %d", len(g.Turns))
	}
	if _, err := g.Guess(Code{0, 1, 2, 3}, at(time.Hour)); !errors.Is(err, ErrFinished) {
		t.Fatalf("guess after win error = %v", err)
	}
}

func TestGuessCopiesInput(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	in := Code{5, 5, 5, 5}
	if _, err := g.Guess(in, at(time.Second)); err != nil {
		t.Fatal(err)
	}
	in[0] = 0
	if g.Turns[0].Code[0] != 5 {
		t.Fatal("stored turn must not alias caller's slice")
	}
}

func TestGuessLoseOnLastGuess(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	for i := range g.Preset.MaxGuesses {
		if g.Status != InProgress {
			t.Fatalf("game ended early after %d guesses", i)
		}
		if _, err := g.Guess(Code{5, 5, 5, 5}, at(time.Duration(i+1)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if g.Status != Lost {
		t.Fatalf("status = %s, want lost", g.Status)
	}
}

func TestWinOnLastGuessIsAWin(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	for i := range g.Preset.MaxGuesses - 1 {
		if _, err := g.Guess(Code{5, 5, 5, 5}, at(time.Duration(i+1)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.Guess(Code{0, 1, 2, 3}, at(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if g.Status != Won {
		t.Fatalf("status = %s, want won", g.Status)
	}
}

func TestGuessInvalid(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	if _, err := g.Guess(Code{0, 1}, at(time.Second)); !errors.Is(err, ErrWrongLength) {
		t.Fatalf("error = %v", err)
	}
	if len(g.Turns) != 0 {
		t.Fatal("invalid guess must not be recorded")
	}
}

func TestPauseResumeExcludesPausedTime(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	if err := g.Pause(at(30 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if g.Status != Paused {
		t.Fatalf("status = %s", g.Status)
	}
	// Pausing twice is harmless.
	if err := g.Pause(at(40 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Guess(Code{0, 1, 2, 3}, at(time.Minute)); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("guess while paused error = %v", err)
	}
	if err := g.Resume(at(24 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Guess(Code{0, 1, 2, 3}, at(24*time.Hour+15*time.Second)); err != nil {
		t.Fatal(err)
	}
	if got := g.Elapsed(at(48 * time.Hour)); got != 45*time.Second {
		t.Fatalf("Elapsed = %v, want 45s", got)
	}
}

func TestHeartbeat(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	if err := g.Heartbeat(at(60 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if !g.Timing.LastSeen.Equal(at(60 * time.Second)) {
		t.Fatalf("LastSeen = %v", g.Timing.LastSeen)
	}
	if err := g.Pause(at(70 * time.Second)); err != nil {
		t.Fatal(err)
	}
	before := g.Timing
	if err := g.Heartbeat(at(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if g.Timing != before {
		t.Fatal("heartbeat on a paused game must not change timing")
	}
}

func TestForfeit(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	if err := g.Forfeit(at(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if g.Status != Forfeited || g.Timing.Running() || !g.FinishedAt.Equal(at(time.Minute)) {
		t.Fatalf("unexpected state after forfeit: %+v", g)
	}
}

func TestActionsOnFinishedGame(t *testing.T) {
	g := newClassic(t, Code{0, 1, 2, 3})
	if err := g.Forfeit(at(time.Second)); err != nil {
		t.Fatal(err)
	}
	actions := map[string]func(time.Time) error{
		"pause":     g.Pause,
		"resume":    g.Resume,
		"heartbeat": g.Heartbeat,
		"forfeit":   g.Forfeit,
	}
	for name, fn := range actions {
		if err := fn(at(time.Minute)); !errors.Is(err, ErrFinished) {
			t.Errorf("%s on finished game error = %v, want ErrFinished", name, err)
		}
	}
}

func TestStatusFinished(t *testing.T) {
	want := map[Status]bool{InProgress: false, Paused: false, Won: true, Lost: true, Forfeited: true}
	for s, w := range want {
		if s.Finished() != w {
			t.Errorf("%s.Finished() = %v, want %v", s, s.Finished(), w)
		}
	}
}
