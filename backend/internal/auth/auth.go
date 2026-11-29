// SPDX-License-Identifier: GPL-3.0-or-later

// Package auth contains credential primitives: password hashing, session
// token generation and input validation. HTTP concerns live in package api.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

// Password length limits. bcrypt ignores input beyond 72 bytes, so longer
// passwords are rejected rather than silently truncated.
const (
	MinPasswordLength = 8
	MaxPasswordLength = 72
)

// Validation and verification errors.
var (
	ErrInvalidUsername = errors.New("username must be 3-24 characters: letters, digits, '_' or '-'")
	ErrInvalidPassword = fmt.Errorf("password must be %d-%d bytes", MinPasswordLength, MaxPasswordLength)
	ErrMismatch        = errors.New("password does not match")
)

var usernameRE = regexp.MustCompile(`^[A-Za-z0-9_-]{3,24}$`)

// ValidateUsername checks the username format.
func ValidateUsername(u string) error {
	if !usernameRE.MatchString(u) {
		return ErrInvalidUsername
	}
	return nil
}

// ValidatePassword checks the password length.
func ValidatePassword(p string) error {
	if len(p) < MinPasswordLength || len(p) > MaxPasswordLength {
		return ErrInvalidPassword
	}
	return nil
}

// Hasher hashes and verifies passwords with bcrypt. Tests use
// bcrypt.MinCost to stay fast; production uses bcrypt.DefaultCost.
type Hasher struct {
	Cost int
	// dummy is a valid hash used to equalise timing when a user is unknown.
	dummy []byte
}

// NewHasher returns a Hasher with the given bcrypt cost.
func NewHasher(cost int) (*Hasher, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("timing-equaliser"), cost)
	if err != nil {
		return nil, fmt.Errorf("init hasher: %w", err)
	}
	return &Hasher{Cost: cost, dummy: dummy}, nil
}

// Hash returns the bcrypt hash of password.
func (h *Hasher) Hash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), h.Cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(b), nil
}

// Verify checks password against hash, returning ErrMismatch on failure.
func (h *Hasher) Verify(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return ErrMismatch
	}
	return nil
}

// VerifyDummy burns the same CPU time as Verify. Call it when the user does
// not exist so response timing does not reveal valid usernames.
func (h *Hasher) VerifyDummy(password string) {
	_ = bcrypt.CompareHashAndPassword(h.dummy, []byte(password))
}

// NewSessionToken returns a random 128-bit token for the client cookie and
// its SHA-256 hash for storage. Only the hash is persisted, so a database
// leak does not expose usable sessions.
func NewSessionToken() (token, hash string) {
	token = rand.Text()
	return token, HashToken(token)
}

// HashToken returns the storage hash of a session token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
