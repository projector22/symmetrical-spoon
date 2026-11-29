// SPDX-License-Identifier: GPL-3.0-or-later
//
// Runtime schemas for every API response. These mirror the Go DTOs in
// backend/internal/api/dto.go; keep the two in sync. Types are inferred from
// the schemas so the compile-time and runtime contracts cannot drift apart.
import { z } from 'zod';

export const difficultySchema = z.enum(['easy', 'classic', 'hard']);
export const statusSchema = z.enum(['in_progress', 'paused', 'won', 'lost', 'forfeited']);

const int = z.number().int();

export const userSchema = z.object({
	id: int,
	username: z.string()
});

export const metaSchema = z.object({
	version: z.string(),
	commit: z.string(),
	date: z.string(),
	allowSignup: z.boolean()
});

export const presetSchema = z.object({
	difficulty: difficultySchema,
	name: z.string(),
	pegs: int.positive(),
	colours: int.positive(),
	allowRepeats: z.boolean(),
	maxGuesses: int.positive()
});

export const turnSchema = z.object({
	colours: z.array(int),
	black: int,
	white: int
});

export const gameSchema = z.object({
	id: int,
	preset: presetSchema,
	status: statusSchema,
	turns: z.array(turnSchema),
	elapsedMs: int,
	running: z.boolean(),
	startedAt: z.string(),
	finishedAt: z.string().nullable(),
	secret: z.array(int).nullable()
});

export const summarySchema = z.object({
	id: int,
	difficulty: difficultySchema,
	status: statusSchema,
	guessCount: int,
	elapsedMs: int,
	startedAt: z.string(),
	finishedAt: z.string().nullable(),
	lastPlayedAt: z.string()
});

export const historySchema = z.object({
	items: z.array(summarySchema),
	total: int,
	limit: int,
	offset: int
});

const aggregate = {
	played: int,
	won: int,
	winRate: z.number(),
	avgGuesses: z.number().nullable(),
	avgMs: int.nullable(),
	bestMs: int.nullable()
};

export const statsSchema = z.array(
	z.object({ difficulty: difficultySchema, lost: int, ...aggregate })
);

export const leaderboardSchema = z.object({
	difficulty: difficultySchema,
	minGames: int,
	rows: z.array(z.object({ rank: int, username: z.string(), ...aggregate }))
});

export const errorSchema = z.object({
	error: z.string(),
	gameId: int.optional()
});

export type Difficulty = z.infer<typeof difficultySchema>;
export type Status = z.infer<typeof statusSchema>;
export type User = z.infer<typeof userSchema>;
export type Meta = z.infer<typeof metaSchema>;
export type Preset = z.infer<typeof presetSchema>;
export type Turn = z.infer<typeof turnSchema>;
export type Game = z.infer<typeof gameSchema>;
export type Summary = z.infer<typeof summarySchema>;
export type History = z.infer<typeof historySchema>;
export type Stats = z.infer<typeof statsSchema>;
export type Leaderboard = z.infer<typeof leaderboardSchema>;
export type LeaderboardRow = Leaderboard['rows'][number];
