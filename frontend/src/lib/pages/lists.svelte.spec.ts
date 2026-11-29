// SPDX-License-Identifier: GPL-3.0-or-later
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { ApiError, api } from '#lib/api/client.ts';
import type { Leaderboard } from '#lib/api/schemas.ts';
import { session } from '#lib/session.svelte.ts';
import { leaderboard, stats, summary, user } from '../../test/factories.ts';
import HistoryPage from './HistoryPage.svelte';
import LeaderboardPage from './LeaderboardPage.svelte';
import StatsPage from './StatsPage.svelte';

afterEach(() => {
	vi.restoreAllMocks();
	session.user = null;
});

describe('HistoryPage', () => {
	it('shows an empty state', async () => {
		vi.spyOn(api, 'history').mockResolvedValue({ items: [], total: 0, limit: 20, offset: 0 });
		await render(HistoryPage);
		await expect.element(page.getByText(/No finished games yet/)).toBeInTheDocument();
		await expect
			.element(page.getByRole('link', { name: 'Play one!' }))
			.toHaveAttribute('href', '/');
	});

	it('lists games and loads more', async () => {
		const history = vi
			.spyOn(api, 'history')
			.mockResolvedValueOnce({
				items: [
					summary({ id: 1, status: 'won', guessCount: 1, finishedAt: '2026-06-01T10:05:00Z' })
				],
				total: 2,
				limit: 1,
				offset: 0
			})
			.mockResolvedValueOnce({
				items: [summary({ id: 2, status: 'lost', difficulty: 'hard', finishedAt: null })],
				total: 2,
				limit: 1,
				offset: 1
			});
		await render(HistoryPage, { pageSize: 1 });
		await expect.element(page.getByText('2 games')).toBeInTheDocument();
		await expect.element(page.getByText(/1\s+guess ·/)).toBeInTheDocument();
		await expect.element(page.getByRole('link').first()).toHaveAttribute('href', '/play/1');

		await page.getByRole('button', { name: 'Load more' }).click();
		expect(history).toHaveBeenLastCalledWith(1, 1);
		await expect.element(page.getByText('Hard')).toBeInTheDocument();
		await expect.element(page.getByRole('button', { name: 'Load more' })).not.toBeInTheDocument();
	});

	it('uses the singular for one game', async () => {
		vi.spyOn(api, 'history').mockResolvedValue({
			items: [summary({ status: 'forfeited' })],
			total: 1,
			limit: 20,
			offset: 0
		});
		await render(HistoryPage);
		await expect.element(page.getByText('1 game', { exact: true })).toBeInTheDocument();
	});

	it('reports errors and retries', async () => {
		vi.spyOn(api, 'history')
			.mockRejectedValueOnce(new ApiError(500, 'history failed'))
			.mockResolvedValue({ items: [summary()], total: 1, limit: 20, offset: 0 });
		await render(HistoryPage);
		await expect.element(page.getByRole('alert').getByText('history failed')).toBeInTheDocument();
		await expect.element(page.getByText(/No finished games yet/)).not.toBeInTheDocument();
		await expect.element(page.getByText('0 games')).not.toBeInTheDocument();
		await page.getByRole('button', { name: 'Retry' }).click();
		await expect.element(page.getByText('1 game', { exact: true })).toBeInTheDocument();
	});
});

describe('StatsPage', () => {
	it('shows totals and per-difficulty stats', async () => {
		vi.spyOn(api, 'stats').mockResolvedValue(stats());
		await render(StatsPage);
		await expect
			.element(page.getByText('5 games played · 3 won · 60% win rate'))
			.toBeInTheDocument();
		await expect.element(page.getByText('Not played yet.')).toBeInTheDocument();
		await expect.element(page.getByText('75%')).toBeInTheDocument();
		await expect.element(page.getByText('1:01')).toBeInTheDocument();
	});

	it('uses the singular for one game', async () => {
		vi.spyOn(api, 'stats').mockResolvedValue([
			{
				difficulty: 'easy',
				played: 1,
				won: 1,
				lost: 0,
				winRate: 1,
				avgGuesses: 3,
				avgMs: 30_000,
				bestMs: 30_000
			}
		]);
		await render(StatsPage);
		await expect
			.element(page.getByText(/1\s+game played · 1 won · 100% win\s+rate/))
			.toBeInTheDocument();
	});

	it('handles no games at all', async () => {
		vi.spyOn(api, 'stats').mockResolvedValue([]);
		await render(StatsPage);
		await expect
			.element(page.getByText('0 games played · 0 won · 0% win rate'))
			.toBeInTheDocument();
	});

	it('reports errors and retries', async () => {
		vi.spyOn(api, 'stats')
			.mockRejectedValueOnce(new ApiError(500, 'stats failed'))
			.mockResolvedValue(stats());
		await render(StatsPage);
		await expect.element(page.getByRole('alert').getByText('stats failed')).toBeInTheDocument();
		await page.getByRole('button', { name: 'Retry' }).click();
		await expect.element(page.getByText(/games played/)).toBeInTheDocument();
	});
});

describe('LeaderboardPage', () => {
	it('shows the classic board and highlights the current user', async () => {
		session.user = user({ username: 'bob' });
		const lb = vi.spyOn(api, 'leaderboard').mockResolvedValue(leaderboard());
		await render(LeaderboardPage);
		expect(lb).toHaveBeenCalledWith('classic');
		await expect.element(page.getByRole('cell', { name: 'alice' })).toBeInTheDocument();
		await expect
			.element(page.getByRole('row').filter({ hasText: 'bob' }))
			.toHaveClass(/bg-indigo-50/);
		await expect
			.element(page.getByRole('tab', { name: 'Classic' }))
			.toHaveAttribute('aria-selected', 'true');
	});

	it('switches difficulty', async () => {
		const lb = vi
			.spyOn(api, 'leaderboard')
			.mockImplementation((d) => Promise.resolve(leaderboard({ difficulty: d, rows: [] })));
		await render(LeaderboardPage);
		await page.getByRole('tab', { name: 'Hard' }).click();
		expect(lb).toHaveBeenLastCalledWith('hard');
		await expect
			.element(page.getByText('Nobody has finished 3 Hard games yet.'))
			.toBeInTheDocument();
	});

	it('ignores responses for a tab that is no longer selected', async () => {
		let resolveClassic: (v: Leaderboard) => void = () => undefined;
		vi.spyOn(api, 'leaderboard').mockImplementation((d) =>
			d === 'classic'
				? new Promise((r) => {
						resolveClassic = r;
					})
				: Promise.resolve(leaderboard({ difficulty: 'easy', rows: [] }))
		);
		await render(LeaderboardPage);
		await page.getByRole('tab', { name: 'Easy' }).click();
		await expect.element(page.getByText(/3\s+Easy games/)).toBeInTheDocument();
		resolveClassic(leaderboard());
		await expect.element(page.getByRole('cell', { name: 'alice' })).not.toBeInTheDocument();
	});

	it('reports errors and retries', async () => {
		vi.spyOn(api, 'leaderboard')
			.mockRejectedValueOnce(new ApiError(500, 'board failed'))
			.mockResolvedValue(leaderboard());
		await render(LeaderboardPage);
		await expect.element(page.getByRole('alert').getByText('board failed')).toBeInTheDocument();
		await page.getByRole('button', { name: 'Retry' }).click();
		await expect.element(page.getByRole('cell', { name: 'alice' })).toBeInTheDocument();
	});
});
