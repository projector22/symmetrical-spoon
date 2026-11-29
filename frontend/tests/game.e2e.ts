// SPDX-License-Identifier: GPL-3.0-or-later
// End-to-end journey against the real backend binary (see playwright.config.ts).
import { expect, test, type Page } from '@playwright/test';

function uniqueName(prefix: string): string {
	return `${prefix}${Date.now().toString(36)}${Math.floor(Math.random() * 1000)}`.slice(0, 24);
}

async function signUp(page: Page, username: string): Promise<void> {
	await page.goto('/signup');
	await page.getByLabel('Username').fill(username);
	await page.getByLabel('Password').fill('correct horse battery');
	await page.getByRole('button', { name: 'Sign up' }).click();
	await expect(page.getByRole('heading', { name: 'New game' })).toBeVisible();
}

test('redirects signed-out visitors to sign in', async ({ page }) => {
	await page.goto('/stats');
	await expect(page).toHaveURL(/\/login$/);
	await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible();
});

test('play, save, resume, give up and review', async ({ page }) => {
	await signUp(page, uniqueName('e2e'));

	// Start a classic game and make a guess.
	await page.getByRole('button', { name: 'Play Classic' }).click();
	await expect(page).toHaveURL(/\/play\/\d+$/);
	const colours = page.getByRole('group', { name: 'Colours' });
	// Every peg colour must actually render (guards the theme variables).
	const backgrounds = await colours
		.getByRole('button')
		.evaluateAll((els) => els.map((el) => getComputedStyle(el).backgroundColor));
	expect(new Set(backgrounds).size).toBe(6);
	expect(backgrounds).not.toContain('rgba(0, 0, 0, 0)');
	for (const name of ['Red (1)', 'Blue (2)', 'Green (3)', 'Yellow (4)']) {
		await colours.getByRole('button', { name }).click();
	}
	await page.getByRole('button', { name: 'Submit guess' }).click();
	await expect(page.getByRole('listitem', { name: 'Guess 1' })).toBeVisible();

	// Save and exit, then find it under Continue.
	await page.getByRole('button', { name: 'Save & exit' }).click();
	await expect(page.getByRole('heading', { name: 'Continue' })).toBeVisible();
	await expect(page.getByText('1/10 guesses')).toBeVisible();

	// Starting another classic game offers the saved one.
	await page.getByRole('button', { name: 'Play Classic' }).click();
	await expect(page.getByText('You already have a saved Classic game.')).toBeVisible();
	await page.getByRole('button', { name: 'Resume' }).first().click();
	await expect(page.getByRole('listitem', { name: 'Guess 1' })).toBeVisible();

	// Give up and see the secret.
	await page.getByRole('button', { name: 'Give up' }).click();
	await page.getByRole('button', { name: 'Yes, give up' }).click();
	await expect(page.getByRole('heading', { name: 'You gave up' })).toBeVisible();
	await expect(page.getByLabel('Secret code')).toBeVisible();
	await page.getByRole('button', { name: 'Home' }).click();

	// History and stats reflect the game.
	await page.goto('/history');
	await expect(page.getByText('1 game', { exact: true })).toBeVisible();
	await expect(page.getByText('Gave up')).toBeVisible();

	await page.goto('/stats');
	await expect(page.getByText('1 game played · 0 won · 0% win rate')).toBeVisible();

	await page.goto('/leaderboard');
	await expect(page.getByRole('tab', { name: 'Classic' })).toHaveAttribute('aria-selected', 'true');

	// Sign out.
	await page.getByRole('button', { name: 'Sign out' }).click();
	await expect(page).toHaveURL(/\/login$/);
});

test('rejects a duplicate username', async ({ page, context }) => {
	const name = uniqueName('dup');
	await signUp(page, name);
	await context.clearCookies();

	await page.goto('/signup');
	await page.getByLabel('Username').fill(name);
	await page.getByLabel('Password').fill('another password');
	await page.getByRole('button', { name: 'Sign up' }).click();
	await expect(page.getByRole('alert')).toContainText('taken');
});

test('is installable as a PWA', async ({ page, request }) => {
	await page.goto('/login');

	const href = await page.locator('link[rel="manifest"]').getAttribute('href');
	expect(href).not.toBeNull();
	const res = await request.get(new URL(href ?? '', page.url()).href);
	expect(res.headers()['content-type']).toBe('application/manifest+json');
	const manifest = (await res.json()) as {
		display: string;
		start_url: string;
		icons: { src: string; sizes: string; purpose: string }[];
	};
	expect(manifest.display).toBe('standalone');
	expect(manifest.start_url).toBe('/');
	expect(manifest.icons.map((i) => i.sizes)).toEqual(
		expect.arrayContaining(['192x192', '512x512'])
	);
	expect(manifest.icons.some((i) => i.purpose === 'maskable')).toBe(true);
	for (const icon of manifest.icons) {
		expect((await request.get(icon.src)).ok(), icon.src).toBe(true);
	}

	// The service worker installs, precaches the shell and takes control.
	const scope = await page.evaluate(async () => {
		const registration = await navigator.serviceWorker.ready;
		return registration.scope;
	});
	expect(new URL(scope).pathname).toBe('/');
});
