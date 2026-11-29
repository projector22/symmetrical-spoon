// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
)

func TestSignupLogsIn(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	resp, _ := c.do(http.MethodPost, "/api/auth/signup", credentialsRequest{Username: "alice", Password: "password123"})
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var cookie *http.Cookie
	for _, ck := range resp.Cookies() {
		if ck.Name == sessionCookie {
			cookie = ck
		}
	}
	require.NotNil(t, cookie)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Equal(t, "/", cookie.Path)

	var me userDTO
	c.call(http.MethodGet, "/api/auth/me", nil, http.StatusOK, &me)
	assert.Equal(t, "alice", me.Username)
	assert.Positive(t, me.ID)
}

func TestSecureCookieOption(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.CookieSecure = true })
	resp, _ := e.client().do(http.MethodPost, "/api/auth/signup", credentialsRequest{Username: "alice", Password: "password123"})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	require.NotEmpty(t, resp.Cookies())
	assert.True(t, resp.Cookies()[0].Secure)
}

func TestSignupValidation(t *testing.T) {
	c := newEnv(t).client()
	tests := map[string]any{
		"bad username":   credentialsRequest{Username: "a b", Password: "password123"},
		"short password": credentialsRequest{Username: "alice", Password: "short"},
		"not json":       "nope",
		"unknown field":  `{"username":"alice","password":"password123","admin":true}`,
		"trailing data":  `{"username":"alice","password":"password123"} {}`,
		"too large":      `{"username":"` + strings.Repeat("a", maxBodyBytes) + `"}`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			eb := c.errorOf(http.MethodPost, "/api/auth/signup", body, http.StatusBadRequest)
			assert.NotEmpty(t, eb.Error)
		})
	}
}

func TestSignupDuplicate(t *testing.T) {
	e := newEnv(t)
	e.client().signup("alice")
	eb := e.client().errorOf(http.MethodPost, "/api/auth/signup",
		credentialsRequest{Username: "ALICE", Password: "password123"}, http.StatusConflict)
	assert.Contains(t, eb.Error, "taken")
}

func TestSignupDisabled(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.AllowSignup = false })
	e.client().errorOf(http.MethodPost, "/api/auth/signup",
		credentialsRequest{Username: "alice", Password: "password123"}, http.StatusForbidden)

	var m metaDTO
	e.client().call(http.MethodGet, "/api/meta", nil, http.StatusOK, &m)
	assert.False(t, m.AllowSignup)
}

func TestLogin(t *testing.T) {
	e := newEnv(t)
	e.client().signup("alice")

	c := e.client()
	var u userDTO
	c.call(http.MethodPost, "/api/auth/login", credentialsRequest{Username: "Alice", Password: "password123"}, http.StatusOK, &u)
	assert.Equal(t, "alice", u.Username)
	c.call(http.MethodGet, "/api/auth/me", nil, http.StatusOK, nil)
}

func TestLoginFailures(t *testing.T) {
	e := newEnv(t)
	e.client().signup("alice")
	c := e.client()

	wrong := c.errorOf(http.MethodPost, "/api/auth/login", credentialsRequest{Username: "alice", Password: "nope-nope"}, http.StatusUnauthorized)
	unknown := c.errorOf(http.MethodPost, "/api/auth/login", credentialsRequest{Username: "bob", Password: "password123"}, http.StatusUnauthorized)
	assert.Equal(t, wrong.Error, unknown.Error, "must not reveal which usernames exist")

	c.errorOf(http.MethodPost, "/api/auth/login", "garbage", http.StatusBadRequest)
}

func TestLogout(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.signup("alice")

	resp, _ := c.do(http.MethodPost, "/api/auth/logout", nil)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	c.errorOf(http.MethodGet, "/api/auth/me", nil, http.StatusUnauthorized)

	// Logging out without a session is fine.
	resp, _ = e.client().do(http.MethodPost, "/api/auth/logout", nil)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestUnauthenticated(t *testing.T) {
	c := newEnv(t).client()
	for _, p := range []string{"/api/auth/me", "/api/games/unfinished", "/api/games/1", "/api/me/history", "/api/me/stats", "/api/leaderboard"} {
		c.errorOf(http.MethodGet, p, nil, http.StatusUnauthorized)
	}
	c.errorOf(http.MethodPost, "/api/games", createGameRequest{Difficulty: game.Classic}, http.StatusUnauthorized)
}

func TestBogusSessionClearsCookie(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, e.server.URL+"/api/auth/me", http.NoBody)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "forged"})
	resp, err := c.http.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	require.NotEmpty(t, resp.Cookies())
	assert.Equal(t, -1, resp.Cookies()[0].MaxAge)
}

func TestSessionExpires(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.SessionTTL = time.Hour })
	c := e.client()
	c.signup("alice")
	e.clock.Advance(30 * time.Minute)
	c.call(http.MethodGet, "/api/auth/me", nil, http.StatusOK, nil)
	e.clock.Advance(time.Hour)
	c.errorOf(http.MethodGet, "/api/auth/me", nil, http.StatusUnauthorized)
}

func TestAuthRateLimit(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.AuthRateLimit = 2 })
	c := e.client()
	bad := credentialsRequest{Username: "x", Password: "y"}
	c.errorOf(http.MethodPost, "/api/auth/login", bad, http.StatusUnauthorized)
	c.errorOf(http.MethodPost, "/api/auth/login", bad, http.StatusUnauthorized)
	eb := c.errorOf(http.MethodPost, "/api/auth/login", bad, http.StatusTooManyRequests)
	assert.Contains(t, eb.Error, "too many")
}

func TestMetaHealthAndPresets(t *testing.T) {
	c := newEnv(t).client()

	var m metaDTO
	c.call(http.MethodGet, "/api/meta", nil, http.StatusOK, &m)
	assert.Equal(t, "dev", m.Version)
	assert.True(t, m.AllowSignup)

	var health map[string]string
	c.call(http.MethodGet, "/healthz", nil, http.StatusOK, &health)
	assert.Equal(t, "ok", health["status"])

	var presets []game.Preset
	c.call(http.MethodGet, "/api/presets", nil, http.StatusOK, &presets)
	assert.Equal(t, game.Presets(), presets)
}

func TestNotFoundAndFallback(t *testing.T) {
	c := newEnv(t).client()
	c.errorOf(http.MethodGet, "/api/does-not-exist", nil, http.StatusNotFound)
	c.errorOf(http.MethodGet, "/some/page", nil, http.StatusNotFound)

	spa := newEnv(t, func(o *Options) {
		o.Fallback = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("spa"))
		})
	}).client()
	resp, body := spa.do(http.MethodGet, "/history", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "spa", string(body))
	assert.Equal(t, "nosniff", resp.Header.Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", resp.Header.Get("X-Frame-Options"))
}
