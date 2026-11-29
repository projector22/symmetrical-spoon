// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestScore(t *testing.T) {
	tests := []struct {
		name          string
		secret, guess Code
		want          Feedback
	}{
		{"all exact", Code{0, 1, 2, 3}, Code{0, 1, 2, 3}, Feedback{4, 0}},
		{"none", Code{0, 1, 2, 3}, Code{4, 4, 5, 5}, Feedback{0, 0}},
		{"all misplaced", Code{0, 1, 2, 3}, Code{3, 2, 1, 0}, Feedback{0, 4}},
		{"mixed", Code{0, 1, 2, 3}, Code{0, 2, 1, 5}, Feedback{1, 2}},
		// Duplicate handling: a peg must never be counted twice.
		{"guess dup, secret single, exact", Code{0, 1, 2, 3}, Code{0, 0, 4, 4}, Feedback{1, 0}},
		{"guess dup, secret single, misplaced", Code{0, 1, 2, 3}, Code{4, 0, 0, 4}, Feedback{0, 1}},
		{"secret dup, guess single", Code{1, 1, 2, 2}, Code{1, 3, 3, 3}, Feedback{1, 0}},
		{"secret dup, guess dup swapped", Code{1, 1, 2, 2}, Code{2, 2, 1, 1}, Feedback{0, 4}},
		{"secret dup, guess triple", Code{1, 1, 2, 3}, Code{1, 1, 1, 0}, Feedback{2, 0}},
		{"secret triple partial", Code{5, 5, 5, 0}, Code{0, 5, 1, 1}, Feedback{1, 1}},
		{"all same colour", Code{2, 2, 2, 2}, Code{2, 2, 2, 2}, Feedback{4, 0}},
		{"five pegs", Code{0, 1, 2, 3, 4}, Code{4, 1, 0, 7, 7}, Feedback{1, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Score(tt.secret, tt.guess); got != tt.want {
				t.Fatalf("Score(%v, %v) = %+v, want %+v", tt.secret, tt.guess, got, tt.want)
			}
		})
	}
}

// TestScoreSymmetric checks a known property: swapping secret and guess
// yields the same feedback.
func TestScoreSymmetric(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	p, _ := Lookup(Hard)
	for range 500 {
		a, b := NewSecret(p, r), NewSecret(p, r)
		if Score(a, b) != Score(b, a) {
			t.Fatalf("Score not symmetric for %v / %v", a, b)
		}
	}
}

func TestValidateGuess(t *testing.T) {
	easy, _ := Lookup(Easy)
	classic, _ := Lookup(Classic)
	tests := []struct {
		name  string
		p     Preset
		guess Code
		want  error
	}{
		{"valid easy", easy, Code{0, 1, 2, 5}, nil},
		{"valid classic repeats", classic, Code{0, 0, 0, 0}, nil},
		{"too short", easy, Code{0, 1, 2}, ErrWrongLength},
		{"too long", easy, Code{0, 1, 2, 3, 4}, ErrWrongLength},
		{"nil", easy, nil, ErrWrongLength},
		{"negative colour", easy, Code{0, 1, 2, -1}, ErrColourOutOfRange},
		{"colour too high", classic, Code{0, 1, 2, 6}, ErrColourOutOfRange},
		{"repeats on easy", easy, Code{0, 1, 1, 2}, ErrRepeatsNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGuess(tt.p, tt.guess)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ValidateGuess() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestNewSecretSatisfiesPreset(t *testing.T) {
	r := rand.New(rand.NewPCG(42, 7))
	for _, p := range Presets() {
		t.Run(string(p.Difficulty), func(t *testing.T) {
			for range 200 {
				s := NewSecret(p, r)
				if err := ValidateGuess(p, s); err != nil {
					t.Fatalf("secret %v invalid for %s: %v", s, p.Difficulty, err)
				}
			}
		})
	}
}

func TestNewSecretUsesRepeatsWhenAllowed(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	p, _ := Lookup(Classic)
	for range 1000 {
		s := NewSecret(p, r)
		seen := map[int]bool{}
		for _, c := range s {
			if seen[c] {
				return
			}
			seen[c] = true
		}
	}
	t.Fatal("expected at least one secret with a repeated colour")
}

func TestSystemRandProducesValidSecrets(t *testing.T) {
	for _, p := range Presets() {
		if err := ValidateGuess(p, NewSecret(p, SystemRand)); err != nil {
			t.Fatalf("%s: %v", p.Difficulty, err)
		}
	}
}

func TestCodeRoundTrip(t *testing.T) {
	c := Code{0, 7, 3, 3, 1}
	if got := c.String(); got != "0,7,3,3,1" {
		t.Fatalf("String() = %q", got)
	}
	parsed, err := ParseCode(c.String())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(parsed, c) {
		t.Fatalf("round trip = %v, want %v", parsed, c)
	}
}

func TestParseCodeErrors(t *testing.T) {
	for _, in := range []string{"", "1,,2", "a,b", "1, 2"} {
		if _, err := ParseCode(in); !errors.Is(err, ErrMalformedCode) {
			t.Errorf("ParseCode(%q) error = %v, want ErrMalformedCode", in, err)
		}
	}
}
