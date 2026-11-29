// SPDX-License-Identifier: GPL-3.0-or-later
import { goto } from '$app/navigation';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { api } from '#lib/api/client.ts';
import { session } from '#lib/session.svelte.ts';
import { user } from '../../test/factories.ts';
import LoginPage from './LoginPage.svelte';
import SignupPage from './SignupPage.svelte';

beforeEach(() => {
	vi.mocked(goto).mockClear();
	session.user = null;
	session.allowSignup = true;
});

afterEach(() => {
	vi.restoreAllMocks();
});

async function submit(username: string, password: string, button: string): Promise<void> {
	await page.getByLabelText('Username').fill(username);
	await page.getByLabelText('Password').fill(password);
	await page.getByRole('button', { name: button }).click();
}

describe('LoginPage', () => {
	it('signs in and goes home', async () => {
		const login = vi.spyOn(api, 'login').mockResolvedValue(user());
		await render(LoginPage);
		await submit('alice', 'password123', 'Sign in');
		expect(login).toHaveBeenCalledWith('alice', 'password123');
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/');
		});
		expect(session.user).toEqual(user());
	});

	it('hides the sign-up link when sign-up is disabled', async () => {
		session.allowSignup = false;
		await render(LoginPage);
		await expect
			.element(page.getByRole('link', { name: 'Create an account' }))
			.not.toBeInTheDocument();
	});
});

describe('SignupPage', () => {
	it('creates an account and goes home', async () => {
		const signup = vi.spyOn(api, 'signup').mockResolvedValue(user());
		await render(SignupPage);
		await submit('alice', 'password123', 'Sign up');
		expect(signup).toHaveBeenCalledWith('alice', 'password123');
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/');
		});
	});

	it('explains when sign-up is closed', async () => {
		session.allowSignup = false;
		await render(SignupPage);
		await expect
			.element(page.getByRole('heading', { name: 'Sign-up is closed' }))
			.toBeInTheDocument();
		await expect
			.element(page.getByRole('link', { name: 'Sign in' }))
			.toHaveAttribute('href', '/login');
	});
});
