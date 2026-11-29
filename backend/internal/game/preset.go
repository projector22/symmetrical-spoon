// SPDX-License-Identifier: GPL-3.0-or-later

// Package game contains the pure Mastermind domain: difficulty presets,
// secret generation, guess validation, scoring, play-time accounting and the
// game state machine. It has no I/O and no dependencies outside the standard
// library so it can be exhaustively unit-tested.
package game

import (
	"errors"
	"fmt"
)

// Difficulty identifies one of the fixed game presets.
type Difficulty string

// The supported difficulties.
const (
	Easy    Difficulty = "easy"
	Classic Difficulty = "classic"
	Hard    Difficulty = "hard"
)

// ErrUnknownDifficulty is returned when a difficulty string matches no preset.
var ErrUnknownDifficulty = errors.New("unknown difficulty")

// Preset describes the rules of a game.
type Preset struct {
	Difficulty   Difficulty `json:"difficulty"`
	Name         string     `json:"name"`
	Pegs         int        `json:"pegs"`
	Colours      int        `json:"colours"`
	AllowRepeats bool       `json:"allowRepeats"`
	MaxGuesses   int        `json:"maxGuesses"`
}

// presets is ordered from easiest to hardest.
var presets = []Preset{
	{Difficulty: Easy, Name: "Easy", Pegs: 4, Colours: 6, AllowRepeats: false, MaxGuesses: 10},
	{Difficulty: Classic, Name: "Classic", Pegs: 4, Colours: 6, AllowRepeats: true, MaxGuesses: 10},
	{Difficulty: Hard, Name: "Hard", Pegs: 5, Colours: 8, AllowRepeats: true, MaxGuesses: 10},
}

// Presets returns all presets ordered from easiest to hardest. The returned
// slice is a copy and may be modified by the caller.
func Presets() []Preset {
	out := make([]Preset, len(presets))
	copy(out, presets)
	return out
}

// Lookup returns the preset for a difficulty.
func Lookup(d Difficulty) (Preset, error) {
	for _, p := range presets {
		if p.Difficulty == d {
			return p, nil
		}
	}
	return Preset{}, fmt.Errorf("%w: %q", ErrUnknownDifficulty, d)
}
