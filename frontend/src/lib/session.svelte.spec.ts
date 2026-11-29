// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { meta, user } from '../test/factories.ts';
import { Session, session, type SessionApi } from './session.svelte.ts';

function fakeApi(overrides: Partial<SessionApi> = {}): SessionApi {
	return {
		meta: vi.fn(() => Promise.resolve(meta({ allowSignup: false, version: '2.0.0' }))),
		me: vi.fn(() => Promise.resolve(user())),
		login: vi.fn(() => Promise.resolve(user({ username: 'bob' }))),
		signup: vi.fn(() => Promise.resolve(user({ username: 'carol' }))),
		logout: vi.fn(() => Promise.resolve()),
		...overrides
	};
}

describe('Session', () => {
	it('loads metadata and the current user', async () => {
		const s = new Session(fakeApi());
		expect(s.ready).toBe(false);
		await s.init();
		expect(s.ready).toBe(true);
		expect(s.user).toEqual(user());
		expect(s.allowSignup).toBe(false);
		expect(s.version).toBe('2.0.0');
		expect(s.error).toBeNull();
	});

	it('records load errors', async () => {
		const s = new Session(
			fakeApi({ meta: vi.fn(() => Promise.reject(new ApiError(0, 'offline'))) })
		);
		await s.init();
		expect(s.ready).toBe(true);
		expect(s.error).toBe('offline');
	});

	it('logs in, signs up and logs out', async () => {
		const api = fakeApi();
		const s = new Session(api);
		await s.login('bob', 'pw');
		expect(api.login).toHaveBeenCalledWith('bob', 'pw');
		expect(s.user?.username).toBe('bob');

		await s.signup('carol', 'pw');
		expect(s.user?.username).toBe('carol');

		await s.logout();
		expect(s.user).toBeNull();
	});

	it('exports a shared instance', () => {
		expect(session).toBeInstanceOf(Session);
	});
});
