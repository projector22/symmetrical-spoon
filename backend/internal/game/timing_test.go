// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func at(d time.Duration) time.Time { return t0.Add(d) }

func TestTimingRunning(t *testing.T) {
	tm := StartTiming(t0)
	if !tm.Running() {
		t.Fatal("new timing should be running")
	}
	if got := tm.Total(at(30 * time.Second)); got != 30*time.Second {
		t.Fatalf("Total = %v, want 30s", got)
	}
}

func TestTimingPauseExcludesPausedTime(t *testing.T) {
	tm := StartTiming(t0).Pause(at(20 * time.Second))
	if tm.Running() {
		t.Fatal("paused timing should not be running")
	}
	if got := tm.Total(at(5 * time.Hour)); got != 20*time.Second {
		t.Fatalf("paused Total = %v, want 20s", got)
	}
	tm = tm.Resume(at(5 * time.Hour))
	if got := tm.Total(at(5*time.Hour + 10*time.Second)); got != 30*time.Second {
		t.Fatalf("resumed Total = %v, want 30s", got)
	}
}

func TestTimingStaleCap(t *testing.T) {
	tm := StartTiming(t0).Touch(at(60 * time.Second))
	// Not yet stale: 60s + 80s since last seen.
	if got := tm.Total(at(140 * time.Second)); got != 140*time.Second {
		t.Fatalf("fresh Total = %v, want 140s", got)
	}
	// Stale: counting stops at LastSeen (60s).
	if got := tm.Total(at(2 * time.Hour)); got != 60*time.Second {
		t.Fatalf("stale Total = %v, want 60s", got)
	}
}

func TestTimingTouchRestartsStaleClock(t *testing.T) {
	tm := StartTiming(t0).Touch(at(30 * time.Second))
	// Laptop sleeps for an hour, then the tab sends a heartbeat.
	tm = tm.Touch(at(time.Hour))
	if !tm.Running() {
		t.Fatal("clock should still be running")
	}
	if got := tm.Total(at(time.Hour + 15*time.Second)); got != 45*time.Second {
		t.Fatalf("Total after stale touch = %v, want 45s", got)
	}
}

func TestTimingTouchWhilePaused(t *testing.T) {
	tm := StartTiming(t0).Pause(at(10 * time.Second)).Touch(at(time.Hour))
	if tm.Running() {
		t.Fatal("touch must not start a paused clock")
	}
	if tm.LastSeen != at(time.Hour) {
		t.Fatalf("LastSeen = %v", tm.LastSeen)
	}
	if got := tm.Total(at(2 * time.Hour)); got != 10*time.Second {
		t.Fatalf("Total = %v, want 10s", got)
	}
}

func TestTimingResumeWhileRunningDropsIdle(t *testing.T) {
	tm := StartTiming(t0).Touch(at(20 * time.Second))
	tm = tm.Resume(at(3 * time.Hour))
	if got := tm.Total(at(3*time.Hour + 5*time.Second)); got != 25*time.Second {
		t.Fatalf("Total = %v, want 25s", got)
	}
}

func TestTimingNeverNegative(t *testing.T) {
	// Clock skew: "now" earlier than ResumedAt.
	tm := StartTiming(at(time.Minute))
	if got := tm.Total(t0); got != 0 {
		t.Fatalf("Total = %v, want 0", got)
	}
}
