// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"errors"
	"net/http"

	"github.com/projector22/symmetrical-spoon/backend/internal/auth"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
	"github.com/projector22/symmetrical-spoon/backend/internal/version"
)

const sessionCookie = "mm_session"

type userHandler func(w http.ResponseWriter, r *http.Request, u store.User)

// requireUser resolves the session cookie to a user or responds 401.
func (s *Server) requireUser(h userHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "not signed in")
			return
		}
		u, err := s.opts.Store.UserBySession(r.Context(), auth.HashToken(c.Value), s.now())
		if errors.Is(err, store.ErrNotFound) {
			s.clearSessionCookie(w)
			writeError(w, http.StatusUnauthorized, "session expired")
			return
		}
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		h(w, r, u)
	})
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string) {
	// Secure follows COOKIE_SECURE so plain-HTTP self-hosting works.
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is configurable, see above
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(s.opts.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.opts.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is configurable via COOKIE_SECURE
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.opts.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// startSession creates a session for u and sets the cookie.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, u store.User) error {
	token, hash := auth.NewSessionToken()
	now := s.now()
	if err := s.opts.Store.CreateSession(r.Context(), hash, u.ID, now, now.Add(s.opts.SessionTTL)); err != nil {
		return err
	}
	s.setSessionCookie(w, token)
	return nil
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	if err := s.opts.Store.Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) meta(w http.ResponseWriter, _ *http.Request) {
	v := version.Get()
	writeJSON(w, http.StatusOK, metaDTO{
		Version: v.Version, Commit: v.Commit, Date: v.Date, AllowSignup: s.opts.AllowSignup,
	})
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	if !s.opts.AllowSignup {
		writeError(w, http.StatusForbidden, "sign-up is disabled on this server")
		return
	}
	var req credentialsRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.ValidateUsername(req.Username); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.ValidatePassword(req.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := s.opts.Hasher.Hash(req.Password)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	u, err := s.opts.Store.CreateUser(r.Context(), req.Username, hash, s.now())
	if errors.Is(err, store.ErrUsernameTaken) {
		writeError(w, http.StatusConflict, "that username is taken")
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.startSession(w, r, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserDTO(u))
}

const invalidCredentials = "invalid username or password"

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	u, err := s.opts.Store.UserByUsername(r.Context(), req.Username)
	if errors.Is(err, store.ErrNotFound) {
		s.opts.Hasher.VerifyDummy(req.Password)
		writeError(w, http.StatusUnauthorized, invalidCredentials)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.opts.Hasher.Verify(u.PasswordHash, req.Password); err != nil {
		writeError(w, http.StatusUnauthorized, invalidCredentials)
		return
	}
	if err := s.startSession(w, r, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.opts.Store.DeleteSession(r.Context(), auth.HashToken(c.Value)); err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, _ *http.Request, u store.User) {
	writeJSON(w, http.StatusOK, toUserDTO(u))
}
