// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { ApiError } from '#lib/api/client.ts';
import { user } from '../../test/factories.ts';
import AuthForm from './AuthForm.svelte';
import NavBar from './NavBar.svelte';

async function fill(username: string, password: string): Promise<void> {
	await page.getByLabelText('Username').fill(username);
	await page.getByLabelText('Password').fill(password);
}

describe('AuthForm', () => {
	it('submits login credentials', async () => {
		const onsubmit = vi.fn(() => Promise.resolve());
		await render(AuthForm, { mode: 'login', onsubmit });
		await expect.element(page.getByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
		await expect
			.element(page.getByRole('link', { name: 'Create an account' }))
			.toHaveAttribute('href', '/signup');
		await fill(' alice ', 'x');
		await page.getByRole('button', { name: 'Sign in' }).click();
		expect(onsubmit).toHaveBeenCalledWith('alice', 'x');
	});

	it('shows server errors and a busy state', async () => {
		let reject: (e: unknown) => void = () => undefined;
		const onsubmit = vi.fn(
			() =>
				new Promise<void>((_, r) => {
					reject = r;
				})
		);
		await render(AuthForm, { mode: 'login', onsubmit });
		await fill('alice', 'wrong');
		await page.getByRole('button', { name: 'Sign in' }).click();
		await expect.element(page.getByRole('button', { name: 'Please wait…' })).toBeDisabled();
		reject(new ApiError(401, 'invalid username or password'));
		await expect
			.element(page.getByRole('alert').getByText('invalid username or password'))
			.toBeInTheDocument();
	});

	it('validates sign-up input before submitting', async () => {
		const onsubmit = vi.fn(() => Promise.resolve());
		await render(AuthForm, { mode: 'signup', onsubmit });
		await expect
			.element(page.getByRole('link', { name: 'Sign in' }))
			.toHaveAttribute('href', '/login');

		await fill('a b', 'password123');
		await page.getByRole('button', { name: 'Sign up' }).click();
		await expect.element(page.getByRole('alert').getByText(/Usernames are/)).toBeInTheDocument();

		await fill('alice', 'short');
		await page.getByRole('button', { name: 'Sign up' }).click();
		await expect
			.element(page.getByRole('alert').getByText(/Passwords must be/))
			.toBeInTheDocument();
		expect(onsubmit).not.toHaveBeenCalled();

		await fill('alice', 'password123');
		await page.getByRole('button', { name: 'Sign up' }).click();
		expect(onsubmit).toHaveBeenCalledWith('alice', 'password123');
	});

	it('can hide the mode switch', async () => {
		await render(AuthForm, { mode: 'login', showSwitch: false, onsubmit: vi.fn() });
		await expect
			.element(page.getByRole('link', { name: 'Create an account' }))
			.not.toBeInTheDocument();
	});
});

describe('NavBar', () => {
	it('shows the user, highlights the current section and signs out', async () => {
		const onlogout = vi.fn();
		await render(NavBar, { user: user(), pathname: '/history', onlogout });
		await expect.element(page.getByText('alice')).toBeInTheDocument();
		const current = page.getByRole('link', { name: 'History' }).first();
		await expect.element(current).toHaveAttribute('aria-current', 'page');
		await expect
			.element(page.getByRole('link', { name: 'Play' }).first())
			.not.toHaveAttribute('aria-current');
		await page.getByRole('button', { name: 'Sign out' }).click();
		expect(onlogout).toHaveBeenCalledOnce();
	});

	it('marks Play active on the home page', async () => {
		await render(NavBar, { user: user(), pathname: '/', onlogout: vi.fn() });
		await expect
			.element(page.getByRole('link', { name: 'Play' }).first())
			.toHaveAttribute('aria-current', 'page');
	});

	it('treats game screens as part of Play', async () => {
		await render(NavBar, { user: user(), pathname: '/play/3', onlogout: vi.fn() });
		await expect
			.element(page.getByRole('link', { name: 'Play' }).first())
			.toHaveAttribute('aria-current', 'page');
	});
});
