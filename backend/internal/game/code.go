// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

// Code is a sequence of colour indexes in the range [0, Preset.Colours).
type Code []int

// Feedback is the codemaker's response to a guess.
type Feedback struct {
	// Black is the number of pegs with the right colour in the right position.
	Black int `json:"black"`
	// White is the number of pegs with the right colour in the wrong position.
	White int `json:"white"`
}

// Validation errors returned by ValidateGuess and ParseCode.
var (
	ErrWrongLength       = errors.New("guess has the wrong number of pegs")
	ErrColourOutOfRange  = errors.New("guess contains an invalid colour")
	ErrRepeatsNotAllowed = errors.New("repeated colours are not allowed on this difficulty")
	ErrMalformedCode     = errors.New("malformed code")
)

// Rand is the subset of *math/rand/v2.Rand used to generate secrets. It is an
// interface so tests can supply deterministic sources.
type Rand interface {
	IntN(n int) int
	Perm(n int) []int
}

// systemRand adapts the goroutine-safe, randomly seeded top-level
// math/rand/v2 functions to the Rand interface.
type systemRand struct{}

func (systemRand) IntN(n int) int   { return rand.IntN(n) } //nolint:gosec // game secrets need not be cryptographic
func (systemRand) Perm(n int) []int { return rand.Perm(n) } //nolint:gosec // game secrets need not be cryptographic

// SystemRand is a Rand safe for concurrent use, suitable for production.
var SystemRand Rand = systemRand{}

// NewSecret generates a random secret code that satisfies the preset.
func NewSecret(p Preset, r Rand) Code {
	if !p.AllowRepeats {
		return Code(r.Perm(p.Colours)[:p.Pegs])
	}
	secret := make(Code, p.Pegs)
	for i := range secret {
		secret[i] = r.IntN(p.Colours)
	}
	return secret
}

// ValidateGuess checks that a guess is legal for the preset.
func ValidateGuess(p Preset, guess Code) error {
	if len(guess) != p.Pegs {
		return fmt.Errorf("%w: got %d, want %d", ErrWrongLength, len(guess), p.Pegs)
	}
	seen := make(map[int]bool, len(guess))
	for _, c := range guess {
		if c < 0 || c >= p.Colours {
			return fmt.Errorf("%w: %d", ErrColourOutOfRange, c)
		}
		if seen[c] && !p.AllowRepeats {
			return ErrRepeatsNotAllowed
		}
		seen[c] = true
	}
	return nil
}

// Score compares a guess against the secret. Both codes must have the same
// length; callers should run ValidateGuess first.
//
// Black pegs count exact matches. White pegs count, for every colour, the
// overlap between the two codes (the minimum of each colour's occurrences)
// minus the exact matches, so a single peg is never counted twice.
func Score(secret, guess Code) Feedback {
	var fb Feedback
	secretCounts := map[int]int{}
	guessCounts := map[int]int{}
	for i, s := range secret {
		if guess[i] == s {
			fb.Black++
		}
		secretCounts[s]++
		guessCounts[guess[i]]++
	}
	overlap := 0
	for colour, n := range secretCounts {
		overlap += min(n, guessCounts[colour])
	}
	fb.White = overlap - fb.Black
	return fb
}

// String encodes a code as comma-separated colour indexes, e.g. "0,3,3,1".
func (c Code) String() string {
	parts := make([]string, len(c))
	for i, v := range c {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ",")
}

// ParseCode decodes the format produced by Code.String.
func ParseCode(s string) (Code, error) {
	if s == "" {
		return nil, ErrMalformedCode
	}
	parts := strings.Split(s, ",")
	out := make(Code, len(parts))
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("%w: %q", ErrMalformedCode, s)
		}
		out[i] = v
	}
	return out, nil
}
