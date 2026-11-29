// SPDX-License-Identifier: GPL-3.0-or-later
//
// Setup for browser-mode component tests. SvelteKit's runtime modules are
// replaced with lightweight fakes so components can be rendered in isolation.
import { vi } from 'vitest';

// Components send pause beacons on unmount; keep them off the network.
Object.defineProperty(navigator, 'sendBeacon', { configurable: true, value: () => true });

vi.mock('$app/navigation', () => ({
	goto: vi.fn(() => Promise.resolve())
}));

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_match, key: string) => params[key] ?? '')
}));

vi.mock('$app/state', () => ({
	page: {
		url: new URL('http://localhost/'),
		params: {} as Record<string, string>,
		status: 200,
		error: null as { message: string } | null
	}
}));
