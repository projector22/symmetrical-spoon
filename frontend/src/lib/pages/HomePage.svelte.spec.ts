// SPDX-License-Identifier: GPL-3.0-or-later
import { goto } from '$app/navigation';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { ApiError, api } from '#lib/api/client.ts';
import { PRESETS, game, pending, summary } from '../../test/factories.ts';
import HomePage from './HomePage.svelte';

const presets = [PRESETS.easy, PRESETS.classic, PRESETS.hard];

beforeEach(() => {
	vi.mocked(goto).mockClear();
	vi.spyOn(api, 'presets').mockResolvedValue(presets);
	vi.spyOn(api, 'unfinished').mockResolvedValue([]);
});

afterEach(() => {
	vi.restoreAllMocks();
});

describe('HomePage', () => {
	it('offers a new game per difficulty', async () => {
		await render(HomePage);
		await expect.element(page.getByRole('button', { name: 'Play Easy' })).toBeInTheDocument();
		await expect
			.element(page.getByText('5 pegs · 8 colours · repeats allowed · 10 guesses'))
			.toBeInTheDocument();
		await expect.element(page.getByRole('heading', { name: 'Continue' })).not.toBeInTheDocument();
	});

	it('lists saved games to resume', async () => {
		vi.spyOn(api, 'unfinished').mockResolvedValue([
			summary({ id: 7, guessCount: 3, elapsedMs: 65_000 }),
			summary({ id: 8, difficulty: 'hard', status: 'in_progress', guessCount: 0 })
		]);
		await render(HomePage);
		await expect.element(page.getByRole('heading', { name: 'Continue' })).toBeInTheDocument();
		await expect.element(page.getByText('3/10 guesses · 1:05')).toBeInTheDocument();
		await expect
			.element(page.getByRole('link', { name: 'Resume' }).first())
			.toHaveAttribute('href', '/play/7');
	});

	it('shows "?" for a saved game on an unknown preset', async () => {
		vi.spyOn(api, 'presets').mockResolvedValue([PRESETS.easy]);
		vi.spyOn(api, 'unfinished').mockResolvedValue([summary({ guessCount: 1, elapsedMs: 0 })]);
		await render(HomePage);
		await expect.element(page.getByText('1/? guesses · 0:00')).toBeInTheDocument();
	});

	it('starts a game and opens it', async () => {
		const create = vi.spyOn(api, 'createGame').mockResolvedValue(game({ id: 9 }));
		await render(HomePage);
		await page.getByRole('button', { name: 'Play Hard' }).click();
		expect(create).toHaveBeenCalledWith('hard');
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/play/9');
		});
	});

	it('shows progress while starting', async () => {
		vi.spyOn(api, 'createGame').mockReturnValue(pending());
		await render(HomePage);
		await page.getByRole('button', { name: 'Play Easy' }).click();
		await expect.element(page.getByRole('button', { name: 'Starting…' })).toBeDisabled();
	});

	it('offers resume or give-up when a saved game exists', async () => {
		const create = vi
			.spyOn(api, 'createGame')
			.mockRejectedValueOnce(new ApiError(409, 'saved game exists', 7))
			.mockResolvedValue(game({ id: 12 }));
		const forfeit = vi.spyOn(api, 'forfeit').mockResolvedValue(game({ status: 'forfeited' }));
		await render(HomePage);

		await page.getByRole('button', { name: 'Play Classic' }).click();
		await expect
			.element(page.getByText('You already have a saved Classic game.'))
			.toBeInTheDocument();

		await page.getByRole('button', { name: 'Give up & start new' }).click();
		expect(forfeit).toHaveBeenCalledWith(7);
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/play/12');
		});
		expect(create).toHaveBeenCalledTimes(2);
	});

	it('resumes or cancels from the conflict prompt', async () => {
		vi.spyOn(api, 'createGame').mockRejectedValue(new ApiError(409, 'saved game exists', 7));
		await render(HomePage);

		await page.getByRole('button', { name: 'Play Classic' }).click();
		await page.getByRole('button', { name: 'Cancel' }).click();
		await expect.element(page.getByText(/already have a saved/)).not.toBeInTheDocument();

		await page.getByRole('button', { name: 'Play Classic' }).click();
		await page.getByRole('button', { name: 'Resume' }).click();
		expect(goto).toHaveBeenCalledWith('/play/7');
	});

	it('reports a failed give-up', async () => {
		vi.spyOn(api, 'createGame').mockRejectedValue(new ApiError(409, 'saved game exists', 7));
		vi.spyOn(api, 'forfeit').mockRejectedValue(new ApiError(500, 'could not forfeit'));
		await render(HomePage);
		await page.getByRole('button', { name: 'Play Classic' }).click();
		await page.getByRole('button', { name: 'Give up & start new' }).click();
		await expect
			.element(page.getByRole('alert').getByText('could not forfeit'))
			.toBeInTheDocument();
	});

	it('reports other start errors', async () => {
		vi.spyOn(api, 'createGame').mockRejectedValue(new ApiError(409, 'conflict without id'));
		await render(HomePage);
		await page.getByRole('button', { name: 'Play Easy' }).click();
		await expect
			.element(page.getByRole('alert').getByText('conflict without id'))
			.toBeInTheDocument();
	});

	it('reports load errors and retries', async () => {
		vi.spyOn(api, 'presets')
			.mockRejectedValueOnce(new ApiError(0, 'offline'))
			.mockResolvedValue(presets);
		await render(HomePage);
		await expect.element(page.getByRole('alert').getByText('offline')).toBeInTheDocument();
		await page.getByRole('button', { name: 'Retry' }).click();
		await expect.element(page.getByRole('button', { name: 'Play Easy' })).toBeInTheDocument();
	});
});
