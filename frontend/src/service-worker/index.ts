// SPDX-License-Identifier: GPL-3.0-or-later
// Service worker: makes the app installable and lets the shell open offline.
// SvelteKit bundles and registers this file automatically. The decisions
// live in #lib/pwa/strategy.ts (unit tested); this file is only wiring.

// Type-checked with its own tsconfig (WebWorker lib, not DOM).

import { version } from '$app/env';
import { assets, immutable } from '$app/manifest';
import { self as sw } from '$app/service-worker';
import { APP_SHELL, cacheName, precacheList, staleCaches, strategyFor } from '#lib/pwa/strategy.ts';

const CACHE = cacheName(version);
const precached = new Set(precacheList(sw.registration.scope, [...immutable, ...assets]));

sw.addEventListener('install', (event) => {
	event.waitUntil(
		(async () => {
			const cache = await caches.open(CACHE);
			await cache.addAll([...precached]);
			await sw.skipWaiting();
		})()
	);
});

sw.addEventListener('activate', (event) => {
	event.waitUntil(
		(async () => {
			const stale = staleCaches(await caches.keys(), CACHE);
			await Promise.all(stale.map((key) => caches.delete(key)));
			await sw.clients.claim();
		})()
	);
});

async function appShell(request: Request): Promise<Response> {
	try {
		return await fetch(request);
	} catch (err) {
		const shell = await caches.match(APP_SHELL, { cacheName: CACHE });
		if (shell) return shell;
		throw err;
	}
}

async function cacheFirst(request: Request): Promise<Response> {
	const url = new URL(request.url);
	const cached = await caches.match(url.pathname, { cacheName: CACHE });
	return cached ?? fetch(request);
}

sw.addEventListener('fetch', (event) => {
	const { request } = event;
	const strategy = strategyFor(request, sw.location.origin, precached);
	if (strategy === 'app-shell') event.respondWith(appShell(request));
	else if (strategy === 'cache-first') event.respondWith(cacheFirst(request));
});
