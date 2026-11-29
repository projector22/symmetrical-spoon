// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import type { Game } from '#lib/api/schemas.ts';
import { PRESETS, game } from '../../test/factories.ts';
import { GameController, type GameApi } from './controller.svelte.ts';

function fakeApi(overrides: Partial<GameApi> = {}): GameApi {
	return {
		guess: vi.fn((id: number, colours: number[]) =>
			Promise.resolve(game({ id, turns: [{ colours, black: 1, white: 1 }] }))
		),
		pause: vi.fn(() =>
			Promise.resolve(game({ status: 'paused', running: false, elapsedMs: 5000 }))
		),
		resume: vi.fn(() => Promise.resolve(game({ elapsedMs: 5000 }))),
		heartbeat: vi.fn(() => Promise.resolve(game({ elapsedMs: 9000 }))),
		forfeit: vi.fn(() =>
			Promise.resolve(game({ status: 'forfeited', running: false, secret: [0, 1, 2, 3] }))
		),
		...overrides
	};
}

function setup(g: Game = game(), apiOverrides: Partial<GameApi> = {}) {
	let now = 1000;
	const api = fakeApi(apiOverrides);
	const c = new GameController(g, api, () => now);
	return {
		c,
		api,
		advance: (ms: number) => {
			now += ms;
		}
	};
}

describe('composing a guess', () => {
	it('starts empty with the first slot selected', () => {
		const { c } = setup();
		expect(c.draft).toEqual([null, null, null, null]);
		expect(c.selected).toBe(0);
		expect(c.canSubmit).toBe(false);
		expect(c.guessesLeft).toBe(10);
		expect(c.preset).toEqual(PRESETS.classic);
	});

	it('fills slots in order and wraps to empty slots', () => {
		const { c } = setup();
		c.pick(2);
		c.pick(3);
		expect(c.draft).toEqual([2, 3, null, null]);
		expect(c.selected).toBe(2);
		c.selectSlot(0);
		c.pick(5);
		expect(c.draft).toEqual([5, 3, null, null]);
		expect(c.selected).toBe(2); // jumps to the next empty slot
		c.pick(1);
		c.pick(1);
		expect(c.canSubmit).toBe(true);
		// Full draft: selection stays put.
		c.pick(4);
		expect(c.draft).toEqual([5, 3, 1, 4]);
		expect(c.selected).toBe(3);
	});

	it('clears a slot or everything', () => {
		const { c } = setup();
		c.pick(1);
		c.pick(2);
		c.clearSlot(0);
		expect(c.draft).toEqual([null, 2, null, null]);
		expect(c.selected).toBe(0);
		c.clearAll();
		expect(c.draft).toEqual([null, null, null, null]);
	});

	it('blocks repeats on difficulties that forbid them', () => {
		const { c } = setup(game({ preset: PRESETS.easy }));
		for (const colour of [0, 0, 1, 2]) c.pick(colour);
		expect(c.validationError).toMatch(/only be used once/);
		expect(c.canSubmit).toBe(false);
	});

	it('ignores edits when the game is not in progress', () => {
		const { c } = setup(game({ status: 'paused', running: false }));
		c.pick(1);
		c.selectSlot(2);
		c.clearSlot(0);
		c.clearAll();
		expect(c.draft).toEqual([null, null, null, null]);
		expect(c.selected).toBe(0);
		expect(c.canEdit).toBe(false);
	});
});

describe('submitting', () => {
	it('sends the guess and resets the draft', async () => {
		const { c, api } = setup();
		for (const colour of [0, 1, 2, 3]) c.pick(colour);
		await c.submit();
		expect(api.guess).toHaveBeenCalledWith(7, [0, 1, 2, 3]);
		expect(c.game.turns).toHaveLength(1);
		expect(c.draft).toEqual([null, null, null, null]);
		expect(c.selected).toBe(0);
		expect(c.busy).toBe(false);
	});

	it('does nothing when the draft is incomplete', async () => {
		const { c, api } = setup();
		c.pick(0);
		await c.submit();
		expect(api.guess).not.toHaveBeenCalled();
	});

	it('keeps the draft and shows the error when the server rejects it', async () => {
		const { c } = setup(game(), {
			guess: vi.fn(() => Promise.reject(new ApiError(422, 'invalid colour')))
		});
		for (const colour of [0, 1, 2, 3]) c.pick(colour);
		await c.submit();
		expect(c.error).toBe('invalid colour');
		expect(c.draft).toEqual([0, 1, 2, 3]);
	});
});

describe('lifecycle actions', () => {
	it('pauses, resumes and forfeits through the API', async () => {
		const { c, api } = setup();
		await expect(c.pause()).resolves.toBe(true);
		expect(api.pause).toHaveBeenCalledWith(7);
		expect(c.game.status).toBe('paused');

		await expect(c.resume()).resolves.toBe(true);
		expect(c.game.status).toBe('in_progress');

		await expect(c.forfeit()).resolves.toBe(true);
		expect(c.finished).toBe(true);
	});

	it('reports failures', async () => {
		const { c } = setup(game(), { pause: vi.fn(() => Promise.reject(new Error('x'))) });
		await expect(c.pause()).resolves.toBe(false);
		expect(c.error).toMatch(/Something went wrong/);
	});

	it('ignores heartbeat failures', async () => {
		const { c } = setup(game(), { heartbeat: vi.fn(() => Promise.reject(new Error('offline'))) });
		await c.heartbeat();
		expect(c.error).toBeNull();
	});
});

describe('clock', () => {
	it('advances while running and resyncs with the server', async () => {
		const { c, advance } = setup(game({ elapsedMs: 2000 }));
		expect(c.elapsedMs()).toBe(2000);
		advance(1500);
		expect(c.elapsedMs()).toBe(3500);

		await c.heartbeat(); // server says 9000
		expect(c.elapsedMs()).toBe(9000);
		advance(500);
		expect(c.elapsedMs()).toBe(9500);
	});

	it('is frozen while paused', () => {
		const { c, advance } = setup(game({ status: 'paused', running: false, elapsedMs: 4000 }));
		advance(60_000);
		expect(c.elapsedMs()).toBe(4000);
	});

	it('never goes backwards', () => {
		const { c } = setup(game({ elapsedMs: 1000 }));
		expect(c.elapsedMs(0)).toBe(1000);
	});

	it('uses performance.now by default', () => {
		const c = new GameController(game({ elapsedMs: 0 }), fakeApi());
		expect(c.elapsedMs()).toBeGreaterThanOrEqual(0);
	});
});
