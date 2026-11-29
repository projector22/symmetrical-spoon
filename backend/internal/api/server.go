// SPDX-License-Identifier: GPL-3.0-or-later

// Package api implements the JSON HTTP API under /api and the health check,
// and delegates every other path to a fallback handler (the embedded SPA).
package api

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/httprate"

	"github.com/projector22/symmetrical-spoon/backend/internal/auth"
	"github.com/projector22/symmetrical-spoon/backend/internal/game"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
)

// Store is the persistence the API needs. *store.Store implements it.
type Store interface {
	Ping(ctx context.Context) error

	CreateUser(ctx context.Context, username, passwordHash string, now time.Time) (store.User, error)
	UserByUsername(ctx context.Context, username string) (store.User, error)

	CreateSession(ctx context.Context, tokenHash string, userID int64, now, expires time.Time) error
	UserBySession(ctx context.Context, tokenHash string, now time.Time) (store.User, error)
	DeleteSession(ctx context.Context, tokenHash string) error

	CreateGame(ctx context.Context, g *game.Game) error
	Game(ctx context.Context, userID, gameID int64) (*game.Game, error)
	UnfinishedGameID(ctx context.Context, userID int64, d game.Difficulty) (int64, error)
	SaveGame(ctx context.Context, g *game.Game, prevTurns int, now time.Time) error
	ListUnfinished(ctx context.Context, userID int64) ([]store.Summary, error)
	ListFinished(ctx context.Context, userID int64, limit, offset int) ([]store.Summary, int, error)

	UserStats(ctx context.Context, userID int64) ([]store.DifficultyStats, error)
	Leaderboard(ctx context.Context, d game.Difficulty, minGames, limit int) ([]store.LeaderboardRow, error)
}

var _ Store = (*store.Store)(nil)

// Options configures a Server. Store, Hasher and Logger are required.
type Options struct {
	Store         Store
	Hasher        *auth.Hasher
	Logger        *slog.Logger
	Now           func() time.Time // defaults to time.Now
	Rand          game.Rand        // defaults to game.SystemRand
	Fallback      http.Handler     // serves non-API paths; 404 if nil
	AllowSignup   bool
	CookieSecure  bool
	SessionTTL    time.Duration
	AuthRateLimit int // requests per minute per IP for login and signup
}

// Server holds the API's dependencies.
type Server struct {
	opts Options
	// gameMu serialises load-modify-save cycles on games so concurrent
	// requests (e.g. a guess racing a pause beacon) cannot lose updates.
	gameMu  sync.Mutex
	handler http.Handler
}

// New builds a Server and its routes.
func New(o Options) *Server {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Rand == nil {
		o.Rand = game.SystemRand
	}
	if o.Fallback == nil {
		o.Fallback = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusNotFound, "not found")
		})
	}
	s := &Server{opts: o}
	s.handler = s.routes()
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) now() time.Time { return s.opts.Now().UTC() }

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	limit := httprate.LimitBy(s.opts.AuthRateLimit, time.Minute, clientIPKey,
		httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusTooManyRequests, "too many attempts; try again in a minute")
		}),
	)

	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /api/meta", s.meta)
	mux.HandleFunc("GET /api/presets", s.presets)

	mux.Handle("POST /api/auth/signup", limit(http.HandlerFunc(s.signup)))
	mux.Handle("POST /api/auth/login", limit(http.HandlerFunc(s.login)))
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.Handle("GET /api/auth/me", s.requireUser(s.me))

	mux.Handle("POST /api/games", s.requireUser(s.createGame))
	mux.Handle("GET /api/games/unfinished", s.requireUser(s.listUnfinished))
	mux.Handle("GET /api/games/{id}", s.requireUser(s.getGame))
	mux.Handle("POST /api/games/{id}/guesses", s.requireUser(s.guess))
	mux.Handle("POST /api/games/{id}/pause", s.requireUser(s.pause))
	mux.Handle("POST /api/games/{id}/resume", s.requireUser(s.resume))
	mux.Handle("POST /api/games/{id}/heartbeat", s.requireUser(s.heartbeat))
	mux.Handle("POST /api/games/{id}/forfeit", s.requireUser(s.forfeit))

	mux.Handle("GET /api/me/history", s.requireUser(s.history))
	mux.Handle("GET /api/me/stats", s.requireUser(s.stats))
	mux.Handle("GET /api/leaderboard", s.requireUser(s.leaderboard))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	mux.Handle("/", s.opts.Fallback)

	return chain(mux, s.opts.Logger)
}

// clientIPKey rate-limits by the TCP peer address. X-Forwarded-For is
// deliberately ignored because it is client-controlled; behind a reverse
// proxy all clients share the proxy's bucket (see README).
func clientIPKey(r *http.Request) (string, error) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return httprate.CanonicalizeIP(ip), nil
}
