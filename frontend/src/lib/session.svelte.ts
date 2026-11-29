// SPDX-License-Identifier: GPL-3.0-or-later
import { api, errorMessage, type Api } from '#lib/api/client.ts';
import type { User } from '#lib/api/schemas.ts';

export type SessionApi = Pick<Api, 'meta' | 'me' | 'login' | 'signup' | 'logout'>;

/** The signed-in user and server capabilities, shared app-wide. */
export class Session {
	user = $state<User | null>(null);
	allowSignup = $state(true);
	version = $state('');
	ready = $state(false);
	error = $state<string | null>(null);

	readonly #api: SessionApi;

	constructor(sessionApi: SessionApi = api) {
		this.#api = sessionApi;
	}

	/** Loads server metadata and the current user. Safe to call repeatedly. */
	async init(): Promise<void> {
		this.error = null;
		try {
			const [meta, user] = await Promise.all([this.#api.meta(), this.#api.me()]);
			this.allowSignup = meta.allowSignup;
			this.version = meta.version;
			this.user = user;
		} catch (err) {
			this.error = errorMessage(err);
		} finally {
			this.ready = true;
		}
	}

	async login(username: string, password: string): Promise<void> {
		this.user = await this.#api.login(username, password);
	}

	async signup(username: string, password: string): Promise<void> {
		this.user = await this.#api.signup(username, password);
	}

	async logout(): Promise<void> {
		await this.#api.logout();
		this.user = null;
	}
}

export const session = new Session();
