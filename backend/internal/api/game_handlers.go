// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
)

func (s *Server) presets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, game.Presets())
}

func (s *Server) createGame(w http.ResponseWriter, r *http.Request, u store.User) {
	var req createGameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := game.Lookup(req.Difficulty)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.gameMu.Lock()
	defer s.gameMu.Unlock()

	if ok := s.rejectIfUnfinished(w, r, u, p.Difficulty); !ok {
		return
	}
	now := s.now()
	g := game.New(u.ID, p, game.NewSecret(p, s.opts.Rand), now)
	if err := s.opts.Store.CreateGame(r.Context(), g); err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toGameDTO(g, now))
}

// rejectIfUnfinished responds 409 with the saved game's id if the user
// already has an unfinished game on this difficulty. It reports whether the
// caller may proceed.
func (s *Server) rejectIfUnfinished(w http.ResponseWriter, r *http.Request, u store.User, d game.Difficulty) bool {
	id, err := s.opts.Store.UnfinishedGameID(r.Context(), u.ID, d)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return true
	case err != nil:
		s.serverError(w, r, err)
	default:
		writeJSON(w, http.StatusConflict, errorBody{
			Error:  "you already have a saved game on this difficulty",
			GameID: id,
		})
	}
	return false
}

func (s *Server) listUnfinished(w http.ResponseWriter, r *http.Request, u store.User) {
	list, err := s.opts.Store.ListUnfinished(r.Context(), u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	now := s.now()
	out := make([]summaryDTO, len(list))
	for i, sum := range list {
		out[i] = toSummaryDTO(sum, now)
	}
	writeJSON(w, http.StatusOK, out)
}

func gameID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "game not found")
		return 0, false
	}
	return id, true
}

// loadGame fetches the user's game or writes the error response.
func (s *Server) loadGame(w http.ResponseWriter, r *http.Request, u store.User) (*game.Game, bool) {
	id, ok := gameID(w, r)
	if !ok {
		return nil, false
	}
	g, err := s.opts.Store.Game(r.Context(), u.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "game not found")
		return nil, false
	}
	if err != nil {
		s.serverError(w, r, err)
		return nil, false
	}
	return g, true
}

func (s *Server) getGame(w http.ResponseWriter, r *http.Request, u store.User) {
	if g, ok := s.loadGame(w, r, u); ok {
		writeJSON(w, http.StatusOK, toGameDTO(g, s.now()))
	}
}

// mutateGame loads a game, applies fn and saves the result atomically with
// respect to other mutations, then responds with the updated game.
func (s *Server) mutateGame(w http.ResponseWriter, r *http.Request, u store.User, fn func(*game.Game, time.Time) error) {
	s.gameMu.Lock()
	defer s.gameMu.Unlock()

	g, ok := s.loadGame(w, r, u)
	if !ok {
		return
	}
	prev := len(g.Turns)
	now := s.now()
	if err := fn(g, now); err != nil {
		s.gameError(w, r, err)
		return
	}
	if err := s.opts.Store.SaveGame(r.Context(), g, prev, now); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, http.StatusConflict, "the game changed; reload and try again")
			return
		}
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toGameDTO(g, now))
}

func (s *Server) gameError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, game.ErrFinished), errors.Is(err, game.ErrNotRunning):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, game.ErrWrongLength),
		errors.Is(err, game.ErrColourOutOfRange),
		errors.Is(err, game.ErrRepeatsNotAllowed):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		s.serverError(w, r, err)
	}
}

func (s *Server) guess(w http.ResponseWriter, r *http.Request, u store.User) {
	var req guessRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mutateGame(w, r, u, func(g *game.Game, now time.Time) error {
		_, err := g.Guess(req.Colours, now)
		return err
	})
}

func (s *Server) pause(w http.ResponseWriter, r *http.Request, u store.User) {
	s.mutateGame(w, r, u, (*game.Game).Pause)
}

func (s *Server) resume(w http.ResponseWriter, r *http.Request, u store.User) {
	s.mutateGame(w, r, u, (*game.Game).Resume)
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request, u store.User) {
	s.mutateGame(w, r, u, (*game.Game).Heartbeat)
}

func (s *Server) forfeit(w http.ResponseWriter, r *http.Request, u store.User) {
	s.mutateGame(w, r, u, (*game.Game).Forfeit)
}
