// SPDX-License-Identifier: GPL-3.0-or-later
// Smoke tests that each route mounts the right page component.
import { page as appPage } from '$app/state';
import { createRawSnippet } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { api } from '#lib/api/client.ts';
import { session } from '#lib/session.svelte.ts';
import { meta, pending, user } from '../test/factories.ts';
import ErrorPage from './+error.svelte';
import * as layoutOptions from './+layout.ts';
import Layout from './+layout.svelte';
import Home from './+page.svelte';
import History from './history/+page.svelte';
import Leaderboard from './leaderboard/+page.svelte';
import Login from './login/+page.svelte';
import Play from './play/[id]/+page.svelte';
import Signup from './signup/+page.svelte';
import Stats from './stats/+page.svelte';

afterEach(() => {
	vi.restoreAllMocks();
});

describe('routes', () => {
	it('layout options make the app a client-rendered SPA', () => {
		expect(layoutOptions).toMatchObject({ ssr: false, prerender: false, trailingSlash: 'never' });
	});

	it('layout wraps pages in the app shell', async () => {
		vi.spyOn(api, 'meta').mockResolvedValue(meta());
		vi.spyOn(api, 'me').mockResolvedValue(user());
		const children = createRawSnippet(() => ({ render: () => '<p>routed</p>' }));
		await render(Layout, { children });
		await expect.element(page.getByText('routed')).toBeInTheDocument();
	});

	it('home loads presets and saved games', async () => {
		const presets = vi.spyOn(api, 'presets').mockReturnValue(pending());
		const unfinished = vi.spyOn(api, 'unfinished').mockReturnValue(pending());
		await render(Home);
		expect(presets).toHaveBeenCalled();
		expect(unfinished).toHaveBeenCalled();
	});

	it('history loads the first page', async () => {
		const history = vi.spyOn(api, 'history').mockReturnValue(pending());
		await render(History);
		expect(history).toHaveBeenCalledWith(20, 0);
	});

	it('stats loads statistics', async () => {
		const stats = vi.spyOn(api, 'stats').mockReturnValue(pending());
		await render(Stats);
		expect(stats).toHaveBeenCalled();
	});

	it('leaderboard loads the classic board', async () => {
		const leaderboard = vi.spyOn(api, 'leaderboard').mockReturnValue(pending());
		await render(Leaderboard);
		expect(leaderboard).toHaveBeenCalledWith('classic');
	});

	it('login and signup render their forms', async () => {
		session.allowSignup = true;
		await render(Login);
		await expect.element(page.getByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
		await render(Signup);
		await expect
			.element(page.getByRole('heading', { name: 'Create an account' }))
			.toBeInTheDocument();
	});

	it('play reads the game id from the URL', async () => {
		appPage.params.id = '5';
		const get = vi.spyOn(api, 'game').mockReturnValue(pending());
		await render(Play);
		expect(get).toHaveBeenCalledWith(5);
	});

	it('error page distinguishes not-found from failures', async () => {
		appPage.status = 404;
		const { unmount } = await render(ErrorPage);
		await expect.element(page.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument();
		await unmount();

		appPage.status = 500;
		appPage.error = { message: 'Kaboom', status: 500 };
		await render(ErrorPage);
		await expect
			.element(page.getByRole('heading', { name: 'Something went wrong' }))
			.toBeInTheDocument();
		await expect.element(page.getByText('Kaboom')).toBeInTheDocument();
	});
});
