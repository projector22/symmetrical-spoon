// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it } from 'vitest';
import { APP_SHELL, cacheName, precacheList, staleCaches, strategyFor } from './strategy.ts';

const origin = 'https://mm.example';
const precached = new Set(['/_app/immutable/entry.abc.js', '/icons/icon-192.png']);

function get(path: string, mode = 'cors', method = 'GET'): Parameters<typeof strategyFor>[0] {
	return { method, url: new URL(path, origin).href, mode };
}

describe('strategyFor', () => {
	it('never intercepts writes', () => {
		expect(strategyFor(get('/api/games', 'cors', 'POST'), origin, precached)).toBe('passthrough');
	});

	it('leaves other origins alone', () => {
		const req = { method: 'GET', url: 'https://cdn.example/x.js', mode: 'cors' };
		expect(strategyFor(req, origin, precached)).toBe('passthrough');
	});

	it('keeps API and health checks live', () => {
		expect(strategyFor(get('/api/me'), origin, precached)).toBe('passthrough');
		expect(strategyFor(get('/healthz'), origin, precached)).toBe('passthrough');
	});

	it('serves page navigations from the app shell', () => {
		expect(strategyFor(get('/play/3', 'navigate'), origin, precached)).toBe('app-shell');
	});

	it('serves precached files from the cache', () => {
		expect(strategyFor(get('/_app/immutable/entry.abc.js'), origin, precached)).toBe('cache-first');
		expect(strategyFor(get('/icons/icon-192.png?v=1'), origin, precached)).toBe('cache-first');
	});

	it('fetches anything else normally', () => {
		expect(strategyFor(get('/robots.txt'), origin, precached)).toBe('passthrough');
	});
});

describe('cache bookkeeping', () => {
	it('names caches per build and finds stale ones', () => {
		const current = cacheName('123');
		expect(current).toBe('mastermind-123');
		expect(staleCaches(['mastermind-100', current, 'other-cache'], current)).toEqual([
			'mastermind-100'
		]);
	});

	it('precaches the shell plus build and static files as absolute paths', () => {
		const files = [{ path: '_app/immutable/a.js' }, { path: 'icons/icon-192.png' }];
		expect(precacheList(`${origin}/`, files)).toEqual([
			APP_SHELL,
			'/_app/immutable/a.js',
			'/icons/icon-192.png'
		]);
	});
});
