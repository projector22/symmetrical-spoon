-- SPDX-License-Identifier: GPL-3.0-or-later
-- All timestamps are Unix epoch milliseconds (UTC).

-- +goose Up
CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    username      TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    password_hash TEXT    NOT NULL,
    created_at    INTEGER NOT NULL
) STRICT;

CREATE TABLE sessions (
    token_hash TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL
) STRICT;

CREATE INDEX sessions_expires_at ON sessions (expires_at);

CREATE TABLE games (
    id           INTEGER PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    difficulty   TEXT    NOT NULL,
    secret       TEXT    NOT NULL,
    status       TEXT    NOT NULL CHECK (status IN ('in_progress', 'paused', 'won', 'lost', 'forfeited')),
    guess_count  INTEGER NOT NULL DEFAULT 0,
    started_at   INTEGER NOT NULL,
    finished_at  INTEGER,
    elapsed_ms   INTEGER NOT NULL DEFAULT 0,
    resumed_at   INTEGER,
    last_seen_at INTEGER NOT NULL
) STRICT;

-- A player may have at most one unfinished (saved) game per difficulty.
CREATE UNIQUE INDEX games_one_unfinished_per_difficulty
    ON games (user_id, difficulty)
    WHERE status IN ('in_progress', 'paused');

CREATE INDEX games_user_status ON games (user_id, status, finished_at);
CREATE INDEX games_difficulty_status ON games (difficulty, status);

CREATE TABLE guesses (
    game_id    INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    idx        INTEGER NOT NULL,
    colours    TEXT    NOT NULL,
    black      INTEGER NOT NULL,
    white      INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (game_id, idx)
) STRICT;

-- +goose Down
DROP TABLE guesses;
DROP TABLE games;
DROP TABLE sessions;
DROP TABLE users;
