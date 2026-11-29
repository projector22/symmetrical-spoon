// SPDX-License-Identifier: GPL-3.0-or-later
import { goto } from '$app/navigation';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { ApiError, api } from '#lib/api/client.ts';
import type { Game } from '#lib/api/schemas.ts';
import { PRESETS, game } from '../../test/factories.ts';
import PlayPage from './PlayPage.svelte';

let visibility: DocumentVisibilityState = 'visible';

function setVisibility(state: DocumentVisibilityState): void {
	visibility = state;
	document.dispatchEvent(new Event('visibilitychange'));
}

beforeEach(() => {
	visibility = 'visible';
	Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => visibility });
	vi.mocked(goto).mockClear();
	vi.spyOn(api, 'pauseBeacon').mockReturnValue(true);
});

afterEach(() => {
	vi.restoreAllMocks();
});

function loadGame(g: Game = game()) {
	const get = vi.spyOn(api, 'game').mockResolvedValue(g);
	const resume = vi
		.spyOn(api, 'resume')
		.mockResolvedValue({ ...g, status: 'in_progress', running: true });
	return { get, resume };
}

const submitButton = () => page.getByRole('button', { name: 'Submit guess' });

describe('loading', () => {
	it('rejects invalid ids without calling the API', async () => {
		const get = vi.spyOn(api, 'game');
		await render(PlayPage, { id: Number.NaN });
		await expect.element(page.getByRole('alert').getByText('Game not found.')).toBeInTheDocument();
		await expect
			.element(page.getByRole('link', { name: 'Back home' }))
			.toHaveAttribute('href', '/');
		expect(get).not.toHaveBeenCalled();
	});

	it('resumes an unfinished game on open', async () => {
		const { get, resume } = loadGame(game({ status: 'paused', running: false }));
		await render(PlayPage, { id: 7 });
		await expect.element(page.getByRole('heading', { name: 'Classic' })).toBeInTheDocument();
		await expect.element(page.getByRole('timer')).toBeInTheDocument();
		expect(get).toHaveBeenCalledWith(7);
		expect(resume).toHaveBeenCalledWith(7);
	});

	it('shows load errors with a retry', async () => {
		vi.spyOn(api, 'game')
			.mockRejectedValueOnce(new ApiError(404, 'game not found'))
			.mockResolvedValue(game());
		vi.spyOn(api, 'resume').mockResolvedValue(game());
		await render(PlayPage, { id: 7 });
		await expect.element(page.getByRole('alert').getByText('game not found')).toBeInTheDocument();
		await page.getByRole('button', { name: 'Retry' }).click();
		await expect.element(submitButton()).toBeInTheDocument();
	});
});

describe('playing', () => {
	it('builds and submits a guess with the picker', async () => {
		loadGame();
		const guess = vi
			.spyOn(api, 'guess')
			.mockResolvedValue(game({ turns: [{ colours: [0, 1, 2, 3], black: 2, white: 1 }] }));
		await render(PlayPage, { id: 7 });

		await expect.element(submitButton()).toBeDisabled();
		for (const name of ['Red (1)', 'Blue (2)', 'Green (3)', 'Yellow (4)']) {
			await page.getByRole('group', { name: 'Colours' }).getByRole('button', { name }).click();
		}
		await submitButton().click();
		expect(guess).toHaveBeenCalledWith(7, [0, 1, 2, 3]);
		await expect
			.element(page.getByRole('img', { name: '2 exact, 1 wrong place' }))
			.toBeInTheDocument();
	});

	it('supports the keyboard', async () => {
		loadGame();
		const guess = vi.spyOn(api, 'guess').mockResolvedValue(game());
		await render(PlayPage, { id: 7 });
		await expect.element(submitButton()).toBeInTheDocument();

		await userEvent.keyboard('9'); // out of range for 6 colours
		await userEvent.keyboard('{Control>}1{/Control}'); // modifier: ignored
		await userEvent.keyboard('{Enter}'); // incomplete: ignored
		await userEvent.keyboard('1234');
		await userEvent.keyboard('{Backspace}');
		await userEvent.keyboard('6');
		await userEvent.keyboard('{Enter}');
		expect(guess).toHaveBeenCalledWith(7, [0, 1, 2, 5]);
	});

	it('clears the draft', async () => {
		loadGame();
		await render(PlayPage, { id: 7 });
		await expect.element(submitButton()).toBeInTheDocument();
		await userEvent.keyboard('1234');
		await expect.element(submitButton()).toBeEnabled();
		await page.getByRole('button', { name: 'Clear' }).click();
		await expect.element(submitButton()).toBeDisabled();
	});

	it('explains repeat violations', async () => {
		loadGame(game({ preset: PRESETS.easy }));
		await render(PlayPage, { id: 7 });
		await expect.element(submitButton()).toBeInTheDocument();
		await userEvent.keyboard('11');
		await expect.element(page.getByText(/only be used once on Easy/)).toBeInTheDocument();
	});

	it('shows guess errors', async () => {
		loadGame();
		vi.spyOn(api, 'guess').mockRejectedValue(new ApiError(409, 'game is paused'));
		await render(PlayPage, { id: 7 });
		await expect.element(submitButton()).toBeInTheDocument();
		await userEvent.keyboard('1234{Enter}');
		await expect.element(page.getByRole('alert').getByText('game is paused')).toBeInTheDocument();
	});
});

describe('saving and resuming', () => {
	it('saves and exits', async () => {
		loadGame();
		const pause = vi
			.spyOn(api, 'pause')
			.mockResolvedValue(game({ status: 'paused', running: false }));
		await render(PlayPage, { id: 7 });
		await page.getByRole('button', { name: 'Save & exit' }).click();
		expect(pause).toHaveBeenCalledWith(7);
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/');
		});
	});

	it('stays put if saving fails', async () => {
		loadGame();
		vi.spyOn(api, 'pause').mockRejectedValue(new ApiError(500, 'save failed'));
		await render(PlayPage, { id: 7 });
		await page.getByRole('button', { name: 'Save & exit' }).click();
		await expect.element(page.getByRole('alert').getByText('save failed')).toBeInTheDocument();
		expect(goto).not.toHaveBeenCalled();
	});

	it('auto-saves when hidden and resumes when visible', async () => {
		const { resume } = loadGame();
		await render(PlayPage, { id: 7 });
		await expect.element(submitButton()).toBeInTheDocument();

		setVisibility('hidden');
		expect(api.pauseBeacon).toHaveBeenCalledWith(7);

		setVisibility('visible');
		await vi.waitFor(() => {
			expect(resume).toHaveBeenCalledTimes(2);
		});

		window.dispatchEvent(new Event('pagehide'));
		expect(api.pauseBeacon).toHaveBeenCalledTimes(2);
	});

	it('saves when navigating away', async () => {
		loadGame();
		const { unmount } = await render(PlayPage, { id: 7 });
		await expect.element(submitButton()).toBeInTheDocument();
		await unmount();
		expect(api.pauseBeacon).toHaveBeenCalledWith(7);
	});

	it('sends heartbeats while running', async () => {
		loadGame();
		const heartbeat = vi.spyOn(api, 'heartbeat').mockResolvedValue(game());
		await render(PlayPage, { id: 7, heartbeatMs: 20 });
		await vi.waitFor(() => {
			expect(heartbeat).toHaveBeenCalledWith(7);
		});
	});
});

describe('giving up', () => {
	it('asks for confirmation', async () => {
		loadGame();
		const forfeit = vi
			.spyOn(api, 'forfeit')
			.mockResolvedValue(game({ status: 'forfeited', running: false, secret: [0, 1, 2, 3] }));
		await render(PlayPage, { id: 7 });

		await page.getByRole('button', { name: 'Give up' }).click();
		await page.getByRole('button', { name: 'Keep playing' }).click();
		expect(forfeit).not.toHaveBeenCalled();

		await page.getByRole('button', { name: 'Give up' }).click();
		await page.getByRole('button', { name: 'Yes, give up' }).click();
		expect(forfeit).toHaveBeenCalledWith(7);
		await expect.element(page.getByRole('heading', { name: 'You gave up' })).toBeInTheDocument();
	});
});

describe('finished games', () => {
	const won = game({
		status: 'won',
		running: false,
		secret: [0, 1, 2, 3],
		turns: [{ colours: [0, 1, 2, 3], black: 4, white: 0 }]
	});

	it('shows the result without resuming', async () => {
		const { resume } = loadGame(won);
		await render(PlayPage, { id: 7 });
		await expect.element(page.getByRole('heading', { name: 'Code cracked!' })).toBeInTheDocument();
		await expect.element(page.getByRole('region', { name: 'Controls' })).not.toBeInTheDocument();
		expect(resume).not.toHaveBeenCalled();

		await page.getByRole('button', { name: 'Home' }).click();
		expect(goto).toHaveBeenCalledWith('/');
	});

	it('does not save or resume a finished game on visibility changes', async () => {
		const { resume } = loadGame(won);
		await render(PlayPage, { id: 7 });
		await expect.element(page.getByRole('heading', { name: 'Code cracked!' })).toBeInTheDocument();
		setVisibility('hidden');
		setVisibility('visible');
		expect(api.pauseBeacon).not.toHaveBeenCalled();
		expect(resume).not.toHaveBeenCalled();
	});

	it('plays again on the same difficulty', async () => {
		loadGame(won);
		const create = vi.spyOn(api, 'createGame').mockResolvedValue(game({ id: 8 }));
		await render(PlayPage, { id: 7 });
		await page.getByRole('button', { name: 'Play again' }).click();
		expect(create).toHaveBeenCalledWith('classic');
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/play/8');
		});
	});

	it('opens the existing saved game instead of a new one', async () => {
		loadGame(won);
		vi.spyOn(api, 'createGame').mockRejectedValue(new ApiError(409, 'saved', 5));
		await render(PlayPage, { id: 7 });
		await page.getByRole('button', { name: 'Play again' }).click();
		await vi.waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/play/5');
		});
	});

	it('reports play-again failures', async () => {
		loadGame(won);
		vi.spyOn(api, 'createGame').mockRejectedValue(new ApiError(500, 'cannot start'));
		await render(PlayPage, { id: 7 });
		await page.getByRole('button', { name: 'Play again' }).click();
		await vi.waitFor(() => {
			expect(document.body.textContent).toContain('cannot start');
		});
	});
});
