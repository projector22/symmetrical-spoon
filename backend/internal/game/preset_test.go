// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"errors"
	"testing"
)

func TestPresetsOrderedAndCopied(t *testing.T) {
	ps := Presets()
	want := []Difficulty{Easy, Classic, Hard}
	if len(ps) != len(want) {
		t.Fatalf("got %d presets, want %d", len(ps), len(want))
	}
	for i, d := range want {
		if ps[i].Difficulty != d {
			t.Errorf("preset %d = %s, want %s", i, ps[i].Difficulty, d)
		}
	}
	ps[0].Pegs = 99
	if Presets()[0].Pegs == 99 {
		t.Fatal("Presets() must return a copy")
	}
}

func TestPresetsAreSolvable(t *testing.T) {
	for _, p := range Presets() {
		if !p.AllowRepeats && p.Colours < p.Pegs {
			t.Errorf("%s: cannot build a repeat-free code of %d pegs from %d colours", p.Difficulty, p.Pegs, p.Colours)
		}
		if p.MaxGuesses < 1 {
			t.Errorf("%s: MaxGuesses must be positive", p.Difficulty)
		}
	}
}

func TestLookup(t *testing.T) {
	p, err := Lookup(Hard)
	if err != nil {
		t.Fatal(err)
	}
	if p.Pegs != 5 || p.Colours != 8 || !p.AllowRepeats {
		t.Fatalf("unexpected hard preset: %+v", p)
	}
	if _, err := Lookup("impossible"); !errors.Is(err, ErrUnknownDifficulty) {
		t.Fatalf("Lookup(impossible) error = %v", err)
	}
}
