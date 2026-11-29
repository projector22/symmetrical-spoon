// SPDX-License-Identifier: GPL-3.0-or-later
//
// Typed client for the backend JSON API. Every response is validated against
// its schema, so callers receive correctly typed data or an ApiError.
import { z } from 'zod';
import {
	errorSchema,
	gameSchema,
	historySchema,
	leaderboardSchema,
	metaSchema,
	presetSchema,
	statsSchema,
	summarySchema,
	userSchema,
	type Difficulty,
	type User
} from './schemas.ts';

/** An error response (or transport failure) from the API. */
export class ApiError extends Error {
	readonly status: number;
	/** Set on 409 responses that refer to an existing saved game. */
	readonly gameId: number | undefined;

	constructor(status: number, message: string, gameId?: number) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.gameId = gameId;
	}
}

type Method = 'GET' | 'POST';

async function send(method: Method, path: string, body?: unknown): Promise<Response> {
	const init: RequestInit = { method, credentials: 'same-origin' };
	if (body !== undefined) {
		init.headers = { 'Content-Type': 'application/json' };
		init.body = JSON.stringify(body);
	}
	let res: Response;
	try {
		res = await fetch(path, init);
	} catch {
		throw new ApiError(0, 'Could not reach the server. Check your connection and try again.');
	}
	if (!res.ok) {
		throw await toApiError(res);
	}
	return res;
}

async function toApiError(res: Response): Promise<ApiError> {
	let payload: unknown = null;
	try {
		payload = await res.json();
	} catch {
		// Not JSON (e.g. a proxy error page); fall through to a generic message.
	}
	const parsed = errorSchema.safeParse(payload);
	if (parsed.success) {
		return new ApiError(res.status, parsed.data.error, parsed.data.gameId);
	}
	return new ApiError(res.status, `Request failed (${res.status})`);
}

async function request<T>(
	method: Method,
	path: string,
	schema: z.ZodType<T>,
	body?: unknown
): Promise<T> {
	const res = await send(method, path, body);
	let payload: unknown;
	try {
		payload = await res.json();
	} catch {
		throw new ApiError(res.status, 'The server sent an unreadable response.');
	}
	const parsed = schema.safeParse(payload);
	if (!parsed.success) {
		throw new ApiError(res.status, 'The server sent an unexpected response.');
	}
	return parsed.data;
}

const gamePath = (id: number, action?: string): string =>
	action === undefined ? `/api/games/${id}` : `/api/games/${id}/${action}`;

export const api = {
	meta: () => request('GET', '/api/meta', metaSchema),
	presets: () => request('GET', '/api/presets', z.array(presetSchema)),

	/** Returns the signed-in user, or null when there is no valid session. */
	me: async (): Promise<User | null> => {
		try {
			return await request('GET', '/api/auth/me', userSchema);
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) return null;
			throw err;
		}
	},
	signup: (username: string, password: string) =>
		request('POST', '/api/auth/signup', userSchema, { username, password }),
	login: (username: string, password: string) =>
		request('POST', '/api/auth/login', userSchema, { username, password }),
	logout: async (): Promise<void> => {
		await send('POST', '/api/auth/logout');
	},

	createGame: (difficulty: Difficulty) => request('POST', '/api/games', gameSchema, { difficulty }),
	unfinished: () => request('GET', '/api/games/unfinished', z.array(summarySchema)),
	game: (id: number) => request('GET', gamePath(id), gameSchema),
	guess: (id: number, colours: number[]) =>
		request('POST', gamePath(id, 'guesses'), gameSchema, { colours }),
	pause: (id: number) => request('POST', gamePath(id, 'pause'), gameSchema),
	resume: (id: number) => request('POST', gamePath(id, 'resume'), gameSchema),
	heartbeat: (id: number) => request('POST', gamePath(id, 'heartbeat'), gameSchema),
	forfeit: (id: number) => request('POST', gamePath(id, 'forfeit'), gameSchema),
	/**
	 * Pauses a game while the page is being hidden or unloaded. sendBeacon
	 * is used because ordinary requests may be cancelled at that point.
	 */
	pauseBeacon: (id: number): boolean => navigator.sendBeacon(gamePath(id, 'pause')),

	history: (limit: number, offset: number) =>
		request('GET', `/api/me/history?limit=${limit}&offset=${offset}`, historySchema),
	stats: () => request('GET', '/api/me/stats', statsSchema),
	leaderboard: (difficulty: Difficulty) =>
		request('GET', `/api/leaderboard?difficulty=${difficulty}`, leaderboardSchema)
};

export type Api = typeof api;

/** A user-facing message for any thrown value. */
export function errorMessage(err: unknown): string {
	if (err instanceof ApiError) return err.message;
	return 'Something went wrong. Please try again.';
}
