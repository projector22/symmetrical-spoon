// SPDX-License-Identifier: GPL-3.0-or-later
// Pure caching decisions for the service worker (src/service-worker.ts).
// Kept separate so they can be unit tested without a worker runtime.

/** Cache key under which the SPA shell (index.html) is stored. */
export const APP_SHELL = '/';

/**
 * How the service worker should answer a request:
 * - `passthrough`: do not intercept; the browser fetches normally.
 * - `cache-first`: a precached build or static file; serve from the cache.
 * - `app-shell`: a page navigation; try the network, fall back to the
 *   cached shell so the app opens offline.
 */
export type Strategy = 'passthrough' | 'cache-first' | 'app-shell';

export interface RequestLike {
	method: string;
	url: string;
	mode: string;
}

/** Name of the cache for one deployed build; old ones are deleted on activate. */
export function cacheName(version: string): string {
	return `mastermind-${version}`;
}

/**
 * Absolute paths to download when the worker installs: the app shell plus
 * every build and static file. SvelteKit lists files relative to the base
 * path, so they are resolved against the worker's scope.
 */
export function precacheList(scope: string, files: readonly { path: string }[]): string[] {
	return [APP_SHELL, ...files.map((file) => new URL(file.path, scope).pathname)];
}

export function strategyFor(
	request: RequestLike,
	origin: string,
	precached: ReadonlySet<string>
): Strategy {
	if (request.method !== 'GET') return 'passthrough';
	const url = new URL(request.url);
	if (url.origin !== origin) return 'passthrough';
	// Game state, auth and health checks must always be live.
	if (url.pathname.startsWith('/api/') || url.pathname === '/healthz') return 'passthrough';
	if (request.mode === 'navigate') return 'app-shell';
	if (precached.has(url.pathname)) return 'cache-first';
	return 'passthrough';
}

/** Cache names left over from earlier deploys. */
export function staleCaches(keys: readonly string[], current: string): string[] {
	return keys.filter((key) => key !== current && key.startsWith('mastermind-'));
}
