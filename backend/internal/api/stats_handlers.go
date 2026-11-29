// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"net/http"
	"strconv"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
)

// Pagination and leaderboard limits.
const (
	defaultPageSize       = 20
	maxPageSize           = 100
	leaderboardMinGames   = 3
	leaderboardMaxEntries = 50
)

// queryInt parses an optional non-negative integer query parameter.
func queryInt(r *http.Request, name string, def, maxVal int) (int, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 || v > maxVal {
		return 0, false
	}
	return v, true
}

func (s *Server) history(w http.ResponseWriter, r *http.Request, u store.User) {
	limit, ok := queryInt(r, "limit", defaultPageSize, maxPageSize)
	if !ok || limit == 0 {
		writeError(w, http.StatusBadRequest, "limit must be between 1 and 100")
		return
	}
	offset, ok := queryInt(r, "offset", 0, 1<<31-1)
	if !ok {
		writeError(w, http.StatusBadRequest, "offset must be a non-negative integer")
		return
	}
	items, total, err := s.opts.Store.ListFinished(r.Context(), u.ID, limit, offset)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	now := s.now()
	out := historyDTO{Items: make([]summaryDTO, len(items)), Total: total, Limit: limit, Offset: offset}
	for i, it := range items {
		out.Items[i] = toSummaryDTO(it, now)
	}
	writeJSON(w, http.StatusOK, out)
}

// stats returns one entry per preset, including presets never played.
func (s *Server) stats(w http.ResponseWriter, r *http.Request, u store.User) {
	rows, err := s.opts.Store.UserStats(r.Context(), u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	byDiff := make(map[game.Difficulty]store.Aggregate, len(rows))
	for _, row := range rows {
		byDiff[row.Difficulty] = row.Aggregate
	}
	presets := game.Presets()
	out := make([]statsDTO, len(presets))
	for i, p := range presets {
		a := byDiff[p.Difficulty]
		out[i] = statsDTO{
			Difficulty: p.Difficulty,
			Played:     a.Played,
			Won:        a.Won,
			Lost:       a.Played - a.Won,
			WinRate:    winRate(a.Won, a.Played),
			AvgGuesses: a.AvgGuesses,
			AvgMS:      durationMSPtr(a.AvgTime),
			BestMS:     durationMSPtr(a.BestTime),
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) leaderboard(w http.ResponseWriter, r *http.Request, _ store.User) {
	d := game.Difficulty(r.URL.Query().Get("difficulty"))
	if d == "" {
		d = game.Classic
	}
	if _, err := game.Lookup(d); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rows, err := s.opts.Store.Leaderboard(r.Context(), d, leaderboardMinGames, leaderboardMaxEntries)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	out := leaderboardDTO{Difficulty: d, MinGames: leaderboardMinGames, Rows: make([]leaderboardRowDTO, len(rows))}
	for i, row := range rows {
		out.Rows[i] = leaderboardRowDTO{
			Rank:       i + 1,
			Username:   row.Username,
			Played:     row.Played,
			Won:        row.Won,
			WinRate:    winRate(row.Won, row.Played),
			AvgGuesses: row.AvgGuesses,
			AvgMS:      durationMSPtr(row.AvgTime),
			BestMS:     durationMSPtr(row.BestTime),
		}
	}
	writeJSON(w, http.StatusOK, out)
}
