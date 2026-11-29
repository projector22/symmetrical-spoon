// SPDX-License-Identifier: GPL-3.0-or-later
import { goto } from '$app/navigation';
import { createRawSnippet } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { ApiError, api } from '#lib/api/client.ts';
import { session } from '#lib/session.svelte.ts';
import { meta, user } from '../../test/factories.ts';
import AppShell from './AppShell.svelte';

const children = createRawSnippet(() => ({ render: () => '<p>child content</p>' }));

beforeEach(() => {
	session.user = null;
	session.ready = false;
	session.error = null;
	vi.mocked(goto).mockClear();
	vi.spyOn(api, 'meta').mockResolvedValue(meta());
});

afterEach(() => {
	vi.restoreAllMocks();
});

describe('AppShell', () => {
	it('renders private pages for signed-in users', async () => {
		vi.spyOn(api, 'me').mockResolvedValue(user());
		await render(AppShell, { pathname: '/', children });
		await expect.element(page.getByText('child content')).toBeInTheDocument();
		await expect.element(page.getByRole('button', { name: 'Sign out' })).toBeInTheDocument();
		expect(goto).not.toHaveBeenCalled();
	});

	it('sends signed-out users to the login page', async () => {
		vi.spyOn(api, 'me').mockResolvedValue(null);
		await render(AppShell, { pathname: '/stats', children });
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/login', { replace: true });
		});
		await expect.element(page.getByText('child content')).not.toBeInTheDocument();
	});

	it('sends signed-in users away from public pages', async () => {
		vi.spyOn(api, 'me').mockResolvedValue(user());
		await render(AppShell, { pathname: '/login', children });
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/', { replace: true });
		});
	});

	it('shows public pages to signed-out users without the nav bar', async () => {
		vi.spyOn(api, 'me').mockResolvedValue(null);
		await render(AppShell, { pathname: '/signup', children });
		await expect.element(page.getByText('child content')).toBeInTheDocument();
		await expect.element(page.getByRole('button', { name: 'Sign out' })).not.toBeInTheDocument();
		expect(goto).not.toHaveBeenCalled();
	});

	it('shows connection errors with a retry', async () => {
		const me = vi.spyOn(api, 'me').mockRejectedValueOnce(new ApiError(0, 'Server unreachable'));
		me.mockResolvedValue(user());
		await render(AppShell, { pathname: '/', children });
		await expect
			.element(page.getByRole('alert').getByText('Server unreachable'))
			.toBeInTheDocument();
		await page.getByRole('button', { name: 'Retry' }).click();
		await expect.element(page.getByText('child content')).toBeInTheDocument();
	});

	it('signs out', async () => {
		vi.spyOn(api, 'me').mockResolvedValue(user());
		const logout = vi.spyOn(api, 'logout').mockResolvedValue();
		await render(AppShell, { pathname: '/', children });
		await page.getByRole('button', { name: 'Sign out' }).click();
		expect(logout).toHaveBeenCalledOnce();
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/login');
		});
		expect(session.user).toBeNull();
	});

	it('clears the local session even if sign-out fails', async () => {
		vi.spyOn(api, 'me').mockResolvedValue(user());
		vi.spyOn(api, 'logout').mockRejectedValue(new Error('offline'));
		await render(AppShell, { pathname: '/', children });
		await page.getByRole('button', { name: 'Sign out' }).click();
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/login');
		});
		expect(session.user).toBeNull();
	});
});
