// SPDX-License-Identifier: GPL-3.0-or-later

package game

import "time"

// StaleAfter is how long a running game may go without a heartbeat before
// the time since the last heartbeat is treated as idle and not counted.
const StaleAfter = 90 * time.Second

// Timing tracks active play time across pauses and resumes. It is an
// immutable value: every method returns an updated copy.
//
// Play time is the sum of closed segments (Elapsed) plus the currently open
// segment, which starts at ResumedAt. A zero ResumedAt means the clock is
// stopped. LastSeen is the last time the client proved it was still present;
// if a running clock has not been seen for longer than StaleAfter, the open
// segment is capped at LastSeen so a dropped connection never adds idle time.
type Timing struct {
	Elapsed   time.Duration
	ResumedAt time.Time
	LastSeen  time.Time
}

// StartTiming returns a running clock started at now.
func StartTiming(now time.Time) Timing {
	return Timing{ResumedAt: now, LastSeen: now}
}

// Running reports whether the clock is currently counting.
func (t Timing) Running() bool {
	return !t.ResumedAt.IsZero()
}

// stale reports whether a running clock has missed heartbeats as of now.
func (t Timing) stale(now time.Time) bool {
	return now.Sub(t.LastSeen) > StaleAfter
}

// Total returns the active play time as of now.
func (t Timing) Total(now time.Time) time.Duration {
	if !t.Running() {
		return t.Elapsed
	}
	end := now
	if t.stale(now) {
		end = t.LastSeen
	}
	segment := end.Sub(t.ResumedAt)
	if segment < 0 {
		segment = 0
	}
	return t.Elapsed + segment
}

// Pause stops the clock, folding the open segment into Elapsed.
func (t Timing) Pause(now time.Time) Timing {
	return Timing{Elapsed: t.Total(now), LastSeen: now}
}

// Resume starts the clock at now. If the clock was already running, the open
// segment is closed first (respecting the stale cap) so idle time is dropped.
func (t Timing) Resume(now time.Time) Timing {
	return Timing{Elapsed: t.Pause(now).Elapsed, ResumedAt: now, LastSeen: now}
}

// Touch records that the client is present at now. A running clock that had
// gone stale is restarted at now so the idle gap is excluded.
func (t Timing) Touch(now time.Time) Timing {
	if t.Running() && t.stale(now) {
		return t.Resume(now)
	}
	t.LastSeen = now
	return t
}
