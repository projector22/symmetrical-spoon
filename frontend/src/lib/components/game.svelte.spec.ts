// SPDX-License-Identifier: GPL-3.0-or-later
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { GameController, type GameApi } from '#lib/game/controller.svelte.ts';
import { game } from '../../test/factories.ts';
import Board from './Board.svelte';
import GameResult from './GameResult.svelte';
import Timer from './Timer.svelte';

const noopApi: GameApi = {
	guess: vi.fn(),
	pause: vi.fn(),
	resume: vi.fn(),
	heartbeat: vi.fn(),
	forfeit: vi.fn()
};

afterEach(() => {
	vi.useRealTimers();
});

describe('Board', () => {
	it('explains the rules before the first guess and shows the draft row', async () => {
		const c = new GameController(game(), noopApi);
		await render(Board, { controller: c });
		await expect.element(page.getByText(/Make your first guess/)).toBeInTheDocument();
		await expect.element(page.getByRole('group', { name: 'Your next guess' })).toBeInTheDocument();
		await expect.element(page.getByText('10 left')).toBeInTheDocument();
	});

	it('lists previous guesses', async () => {
		const c = new GameController(
			game({ turns: [{ colours: [0, 1, 2, 3], black: 1, white: 2 }] }),
			noopApi
		);
		await render(Board, { controller: c });
		await expect.element(page.getByRole('list', { name: 'Guesses' })).toBeInTheDocument();
		await expect.element(page.getByText('9 left')).toBeInTheDocument();
	});

	it('selects slots, and clears a filled slot when tapped again', async () => {
		const c = new GameController(game(), noopApi);
		await render(Board, { controller: c });
		c.pick(4);
		await page.getByRole('button', { name: 'Slot 3: empty' }).click();
		expect(c.selected).toBe(2);

		await page.getByRole('button', { name: 'Slot 1: colour 5' }).click();
		expect(c.selected).toBe(0);
		await page.getByRole('button', { name: 'Slot 1: colour 5' }).click();
		expect(c.draft[0]).toBeNull();
	});

	it('keeps an empty selected slot selected when tapped again', async () => {
		const c = new GameController(game(), noopApi);
		await render(Board, { controller: c });
		await page.getByRole('button', { name: 'Slot 1: empty' }).click();
		expect(c.selected).toBe(0);
		expect(c.draft[0]).toBeNull();
	});

	it('hides the draft row when the game is over', async () => {
		const c = new GameController(game({ status: 'won', running: false }), noopApi);
		await render(Board, { controller: c });
		await expect
			.element(page.getByRole('group', { name: 'Your next guess' }))
			.not.toBeInTheDocument();
		await expect.element(page.getByRole('group', { name: 'Secret code' })).not.toBeInTheDocument();
	});

	it('reveals the secret as a final row under the guesses', async () => {
		const c = new GameController(
			game({
				status: 'lost',
				running: false,
				secret: [5, 4, 3, 2],
				turns: [{ colours: [0, 1, 2, 3], black: 0, white: 2 }]
			}),
			noopApi
		);
		const { container } = await render(Board, { controller: c });
		const secret = page.getByRole('group', { name: 'Secret code' });
		await expect.element(secret).toBeInTheDocument();
		await expect.element(secret.getByRole('img', { name: 'Orange (6)' })).toBeInTheDocument();
		// The secret row follows the guess list so the two can be compared.
		const list = container.querySelector('ol');
		expect(list?.nextElementSibling?.getAttribute('aria-label')).toBe('Secret code');
	});
});

describe('Timer', () => {
	it('ticks while running', async () => {
		// Only fake intervals so expect.element's polling keeps working.
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
		let ms = 0;
		await render(Timer, { elapsed: () => ms, running: true });
		await expect.element(page.getByRole('timer')).toHaveTextContent('0:00');
		ms = 65_000;
		vi.advanceTimersByTime(300);
		await expect.element(page.getByRole('timer')).toHaveTextContent('1:05');
	});

	it('shows a fixed value when stopped', async () => {
		await render(Timer, { elapsed: () => 3_725_000, running: false });
		await expect.element(page.getByRole('timer')).toHaveTextContent('1:02:05');
	});
});

describe('GameResult', () => {
	it('celebrates a win and focuses the result', async () => {
		const onplayagain = vi.fn();
		await render(GameResult, {
			game: game({
				status: 'won',
				running: false,
				elapsedMs: 61_000,
				secret: [0, 1, 2, 3],
				turns: [{ colours: [0, 1, 2, 3], black: 4, white: 0 }]
			}),
			onplayagain,
			onhome: vi.fn()
		});
		const heading = page.getByRole('heading', { name: 'Code cracked!' });
		await expect.element(heading).toHaveFocus();
		await expect.element(page.getByText('Solved in 1 guess and 1:01.')).toBeInTheDocument();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		await page.getByRole('button', { name: 'Play again' }).click();
		expect(onplayagain).toHaveBeenCalledOnce();
	});

	it('pluralises guesses', async () => {
		await render(GameResult, {
			game: game({
				status: 'won',
				running: false,
				turns: [
					{ colours: [0, 0, 0, 0], black: 0, white: 0 },
					{ colours: [0, 1, 2, 3], black: 4, white: 0 }
				]
			}),
			onplayagain: vi.fn(),
			onhome: vi.fn()
		});
		await expect.element(page.getByText(/Solved in 2 guesses/)).toBeInTheDocument();
	});

	it('points to the revealed secret after a loss', async () => {
		const onhome = vi.fn();
		await render(GameResult, {
			game: game({ status: 'lost', running: false, secret: [5, 4, 3, 2] }),
			onplayagain: vi.fn(),
			onhome
		});
		await expect.element(page.getByRole('heading', { name: 'Out of guesses' })).toBeInTheDocument();
		await expect.element(page.getByText(/shown under your guesses/)).toBeInTheDocument();
		await page.getByRole('button', { name: 'Home' }).click();
		expect(onhome).toHaveBeenCalledOnce();
	});

	it('handles a forfeit without a secret', async () => {
		await render(GameResult, {
			game: game({ status: 'forfeited', running: false, secret: null }),
			onplayagain: vi.fn(),
			onhome: vi.fn()
		});
		await expect.element(page.getByRole('heading', { name: 'You gave up' })).toBeInTheDocument();
		await expect
			.element(page.getByText('Better luck next time.', { exact: true }))
			.toBeInTheDocument();
	});
});
