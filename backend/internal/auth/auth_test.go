// SPDX-License-Identifier: GPL-3.0-or-later

package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestValidateUsername(t *testing.T) {
	for _, ok := range []string{"bob", "Alice_99", "a-b-c", strings.Repeat("x", 24)} {
		assert.NoError(t, ValidateUsername(ok), ok)
	}
	for _, bad := range []string{"", "ab", strings.Repeat("x", 25), "has space", "émile", "semi;colon"} {
		assert.ErrorIs(t, ValidateUsername(bad), ErrInvalidUsername, bad)
	}
}

func TestValidatePassword(t *testing.T) {
	assert.NoError(t, ValidatePassword("12345678"))
	assert.NoError(t, ValidatePassword(strings.Repeat("p", 72)))
	assert.ErrorIs(t, ValidatePassword("1234567"), ErrInvalidPassword)
	assert.ErrorIs(t, ValidatePassword(strings.Repeat("p", 73)), ErrInvalidPassword)
}

func TestHasher(t *testing.T) {
	h, err := NewHasher(bcrypt.MinCost)
	require.NoError(t, err)

	hash, err := h.Hash("correct horse")
	require.NoError(t, err)
	assert.NotEqual(t, "correct horse", hash)

	require.NoError(t, h.Verify(hash, "correct horse"))
	require.ErrorIs(t, h.Verify(hash, "wrong"), ErrMismatch)
	require.ErrorIs(t, h.Verify("not-a-hash", "x"), ErrMismatch)

	h.VerifyDummy("anything") // must not panic
}

func TestNewHasherInvalidCost(t *testing.T) {
	_, err := NewHasher(bcrypt.MaxCost + 1)
	require.Error(t, err)
}

func TestHashErrorOnInvalidCost(t *testing.T) {
	h := &Hasher{Cost: bcrypt.MaxCost + 1}
	_, err := h.Hash("password")
	require.Error(t, err)
}

func TestSessionToken(t *testing.T) {
	tok, hash := NewSessionToken()
	assert.Len(t, tok, 26) // 128 bits, base32
	assert.Len(t, hash, 64)
	assert.Equal(t, HashToken(tok), hash)

	tok2, _ := NewSessionToken()
	assert.NotEqual(t, tok, tok2)
}
