// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"time"

	"github.com/projector22/symmetrical-spoon/backend/internal/game"
	"github.com/projector22/symmetrical-spoon/backend/internal/store"
)

// The JSON shapes in this file are mirrored by frontend/src/lib/api/types.ts.
// Keep them in sync (see .claude/skills/add-api-endpoint).

type userDTO struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type metaDTO struct {
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	Date        string `json:"date"`
	AllowSignup bool   `json:"allowSignup"`
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type createGameRequest struct {
	Difficulty game.Difficulty `json:"difficulty"`
}

type guessRequest struct {
	Colours []int `json:"colours"`
}

type turnDTO struct {
	Colours []int `json:"colours"`
	Black   int   `json:"black"`
	White   int   `json:"white"`
}

type gameDTO struct {
	ID         int64       `json:"id"`
	Preset     game.Preset `json:"preset"`
	Status     game.Status `json:"status"`
	Turns      []turnDTO   `json:"turns"`
	ElapsedMS  int64       `json:"elapsedMs"`
	Running    bool        `json:"running"`
	StartedAt  time.Time   `json:"startedAt"`
	FinishedAt *time.Time  `json:"finishedAt"`
	// Secret is null until the game is finished.
	Secret []int `json:"secret"`
}

type summaryDTO struct {
	ID           int64           `json:"id"`
	Difficulty   game.Difficulty `json:"difficulty"`
	Status       game.Status     `json:"status"`
	GuessCount   int             `json:"guessCount"`
	ElapsedMS    int64           `json:"elapsedMs"`
	StartedAt    time.Time       `json:"startedAt"`
	FinishedAt   *time.Time      `json:"finishedAt"`
	LastPlayedAt time.Time       `json:"lastPlayedAt"`
}

type historyDTO struct {
	Items  []summaryDTO `json:"items"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

type statsDTO struct {
	Difficulty game.Difficulty `json:"difficulty"`
	Played     int             `json:"played"`
	Won        int             `json:"won"`
	Lost       int             `json:"lost"`
	WinRate    float64         `json:"winRate"`
	AvgGuesses *float64        `json:"avgGuesses"`
	AvgMS      *int64          `json:"avgMs"`
	BestMS     *int64          `json:"bestMs"`
}

type leaderboardRowDTO struct {
	Rank       int      `json:"rank"`
	Username   string   `json:"username"`
	Played     int      `json:"played"`
	Won        int      `json:"won"`
	WinRate    float64  `json:"winRate"`
	AvgGuesses *float64 `json:"avgGuesses"`
	AvgMS      *int64   `json:"avgMs"`
	BestMS     *int64   `json:"bestMs"`
}

type leaderboardDTO struct {
	Difficulty game.Difficulty     `json:"difficulty"`
	MinGames   int                 `json:"minGames"`
	Rows       []leaderboardRowDTO `json:"rows"`
}

func toUserDTO(u store.User) userDTO {
	return userDTO{ID: u.ID, Username: u.Username}
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func durationMSPtr(d *time.Duration) *int64 {
	if d == nil {
		return nil
	}
	ms := d.Milliseconds()
	return &ms
}

func winRate(won, played int) float64 {
	if played == 0 {
		return 0
	}
	return float64(won) / float64(played)
}

func toGameDTO(g *game.Game, now time.Time) gameDTO {
	turns := make([]turnDTO, len(g.Turns))
	for i, t := range g.Turns {
		turns[i] = turnDTO{Colours: t.Code, Black: t.Feedback.Black, White: t.Feedback.White}
	}
	dto := gameDTO{
		ID:         g.ID,
		Preset:     g.Preset,
		Status:     g.Status,
		Turns:      turns,
		ElapsedMS:  g.Elapsed(now).Milliseconds(),
		Running:    g.Status == game.InProgress,
		StartedAt:  g.StartedAt,
		FinishedAt: timePtr(g.FinishedAt),
	}
	if g.Status.Finished() {
		dto.Secret = g.Secret
	}
	return dto
}

func toSummaryDTO(s store.Summary, now time.Time) summaryDTO {
	return summaryDTO{
		ID:           s.ID,
		Difficulty:   s.Difficulty,
		Status:       s.Status,
		GuessCount:   s.GuessCount,
		ElapsedMS:    s.Timing.Total(now).Milliseconds(),
		StartedAt:    s.StartedAt,
		FinishedAt:   timePtr(s.FinishedAt),
		LastPlayedAt: s.Timing.LastSeen,
	}
}
