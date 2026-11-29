// SPDX-License-Identifier: GPL-3.0-or-later
// Test data builders. Excluded from coverage.
import type {
	Difficulty,
	Game,
	Leaderboard,
	Meta,
	Preset,
	Stats,
	Summary,
	User
} from '#lib/api/schemas.ts';

export const PRESETS: Record<Difficulty, Preset> = {
	easy: {
		difficulty: 'easy',
		name: 'Easy',
		pegs: 4,
		colours: 6,
		allowRepeats: false,
		maxGuesses: 10
	},
	classic: {
		difficulty: 'classic',
		name: 'Classic',
		pegs: 4,
		colours: 6,
		allowRepeats: true,
		maxGuesses: 10
	},
	hard: {
		difficulty: 'hard',
		name: 'Hard',
		pegs: 5,
		colours: 8,
		allowRepeats: true,
		maxGuesses: 10
	}
};

export const user = (overrides: Partial<User> = {}): User => ({
	id: 1,
	username: 'alice',
	...overrides
});

export const meta = (overrides: Partial<Meta> = {}): Meta => ({
	version: '1.0.0',
	commit: 'abc',
	date: '2026-01-01',
	allowSignup: true,
	...overrides
});

export const game = (overrides: Partial<Game> = {}): Game => ({
	id: 7,
	preset: PRESETS.classic,
	status: 'in_progress',
	turns: [],
	elapsedMs: 0,
	running: true,
	startedAt: '2026-06-01T10:00:00Z',
	finishedAt: null,
	secret: null,
	...overrides
});

export const summary = (overrides: Partial<Summary> = {}): Summary => ({
	id: 7,
	difficulty: 'classic',
	status: 'paused',
	guessCount: 2,
	elapsedMs: 65_000,
	startedAt: '2026-06-01T10:00:00Z',
	finishedAt: null,
	lastPlayedAt: '2026-06-01T10:01:05Z',
	...overrides
});

export const stats = (): Stats => [
	{
		difficulty: 'easy',
		played: 0,
		won: 0,
		lost: 0,
		winRate: 0,
		avgGuesses: null,
		avgMs: null,
		bestMs: null
	},
	{
		difficulty: 'classic',
		played: 4,
		won: 3,
		lost: 1,
		winRate: 0.75,
		avgGuesses: 4.5,
		avgMs: 90_000,
		bestMs: 61_000
	},
	{
		difficulty: 'hard',
		played: 1,
		won: 0,
		lost: 1,
		winRate: 0,
		avgGuesses: null,
		avgMs: null,
		bestMs: null
	}
];

export const leaderboard = (overrides: Partial<Leaderboard> = {}): Leaderboard => ({
	difficulty: 'classic',
	minGames: 3,
	rows: [
		{
			rank: 1,
			username: 'alice',
			played: 5,
			won: 5,
			winRate: 1,
			avgGuesses: 4.2,
			avgMs: 80_000,
			bestMs: 40_000
		},
		{
			rank: 2,
			username: 'bob',
			played: 3,
			won: 1,
			winRate: 1 / 3,
			avgGuesses: null,
			avgMs: null,
			bestMs: null
		}
	],
	...overrides
});

/** A promise that never settles, for testing loading states. */
export function pending<T>(): Promise<T> {
	return new Promise<T>(() => undefined);
}
