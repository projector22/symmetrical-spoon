// SPDX-License-Identifier: GPL-3.0-or-later
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest';
import { game, leaderboard, meta, stats, summary, user } from '../../test/factories.ts';
import { ApiError, api, errorMessage } from './client.ts';

let fetchMock: Mock<typeof fetch>;

function respond(status: number, body?: unknown): Response {
	const text = body === undefined ? null : typeof body === 'string' ? body : JSON.stringify(body);
	return new Response(text, { status, headers: { 'Content-Type': 'application/json' } });
}

function lastCall(): { url: string; init: RequestInit } {
	const call = fetchMock.mock.lastCall;
	if (!call) throw new Error('fetch was not called');
	const [url, init] = call;
	return { url: url instanceof Request ? url.url : url.toString(), init: init ?? {} };
}

beforeEach(() => {
	fetchMock = vi.fn<typeof fetch>();
	vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
	vi.unstubAllGlobals();
});

describe('successful requests', () => {
	it('GETs and validates JSON', async () => {
		fetchMock.mockResolvedValue(respond(200, meta()));
		await expect(api.meta()).resolves.toEqual(meta());
		const { url, init } = lastCall();
		expect(url).toBe('/api/meta');
		expect(init.method).toBe('GET');
		expect(init.credentials).toBe('same-origin');
		expect(init.body).toBeUndefined();
	});

	it('POSTs JSON bodies', async () => {
		fetchMock.mockResolvedValue(respond(201, user()));
		await api.signup('alice', 'password123');
		const { url, init } = lastCall();
		expect(url).toBe('/api/auth/signup');
		expect(init.method).toBe('POST');
		expect(init.headers).toEqual({ 'Content-Type': 'application/json' });
		expect(init.body).toBe(JSON.stringify({ username: 'alice', password: 'password123' }));
	});

	it.each([
		['presets', () => api.presets(), '/api/presets', []],
		['login', () => api.login('a', 'b'), '/api/auth/login', user()],
		['createGame', () => api.createGame('hard'), '/api/games', game()],
		['unfinished', () => api.unfinished(), '/api/games/unfinished', [summary()]],
		['game', () => api.game(3), '/api/games/3', game()],
		['guess', () => api.guess(3, [0, 1, 2, 3]), '/api/games/3/guesses', game()],
		['pause', () => api.pause(3), '/api/games/3/pause', game()],
		['resume', () => api.resume(3), '/api/games/3/resume', game()],
		['heartbeat', () => api.heartbeat(3), '/api/games/3/heartbeat', game()],
		['forfeit', () => api.forfeit(3), '/api/games/3/forfeit', game()],
		[
			'history',
			() => api.history(20, 40),
			'/api/me/history?limit=20&offset=40',
			{ items: [], total: 0, limit: 20, offset: 40 }
		],
		['stats', () => api.stats(), '/api/me/stats', stats()],
		[
			'leaderboard',
			() => api.leaderboard('easy'),
			'/api/leaderboard?difficulty=easy',
			leaderboard()
		]
	])('%s calls the right endpoint', async (_name, call, path, body) => {
		fetchMock.mockResolvedValue(respond(200, body));
		await expect(call()).resolves.toEqual(body);
		expect(lastCall().url).toBe(path);
	});

	it('logout sends a POST and ignores the empty body', async () => {
		fetchMock.mockResolvedValue(new Response(null, { status: 204 }));
		await expect(api.logout()).resolves.toBeUndefined();
		expect(lastCall().init.method).toBe('POST');
	});
});

describe('me', () => {
	it('returns the user', async () => {
		fetchMock.mockResolvedValue(respond(200, user()));
		await expect(api.me()).resolves.toEqual(user());
	});

	it('returns null when signed out', async () => {
		fetchMock.mockResolvedValue(respond(401, { error: 'not signed in' }));
		await expect(api.me()).resolves.toBeNull();
	});

	it('rethrows other errors', async () => {
		fetchMock.mockResolvedValue(respond(500, { error: 'boom' }));
		await expect(api.me()).rejects.toThrow('boom');
	});
});

describe('errors', () => {
	it('uses the server error message and game id', async () => {
		fetchMock.mockResolvedValue(respond(409, { error: 'saved game exists', gameId: 12 }));
		const err = await api.createGame('classic').catch((e: unknown) => e);
		expect(err).toBeInstanceOf(ApiError);
		expect(err).toMatchObject({ status: 409, message: 'saved game exists', gameId: 12 });
	});

	it('falls back to a generic message for non-JSON errors', async () => {
		fetchMock.mockResolvedValue(new Response('<html>Bad Gateway</html>', { status: 502 }));
		await expect(api.meta()).rejects.toMatchObject({
			status: 502,
			message: 'Request failed (502)'
		});
	});

	it('reports network failures', async () => {
		fetchMock.mockRejectedValue(new TypeError('Failed to fetch'));
		await expect(api.meta()).rejects.toMatchObject({ status: 0 });
	});

	it('rejects responses that do not match the schema', async () => {
		fetchMock.mockResolvedValue(respond(200, { nope: true }));
		await expect(api.meta()).rejects.toThrow('unexpected response');
	});

	it('rejects unreadable success bodies', async () => {
		fetchMock.mockResolvedValue(respond(200, 'not json'));
		await expect(api.meta()).rejects.toThrow('unreadable response');
	});
});

describe('pauseBeacon', () => {
	it('uses navigator.sendBeacon', () => {
		const sendBeacon = vi.fn(() => true);
		vi.stubGlobal('navigator', { sendBeacon });
		expect(api.pauseBeacon(5)).toBe(true);
		expect(sendBeacon).toHaveBeenCalledWith('/api/games/5/pause');
	});
});

describe('errorMessage', () => {
	it('prefers ApiError messages', () => {
		expect(errorMessage(new ApiError(400, 'bad'))).toBe('bad');
		expect(errorMessage(new Error('internal detail'))).toBe(
			'Something went wrong. Please try again.'
		);
		expect(errorMessage('x')).toBe('Something went wrong. Please try again.');
	});
});
