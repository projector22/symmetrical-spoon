// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import Alert from './Alert.svelte';
import ColourPicker from './ColourPicker.svelte';
import FeedbackPegs from './FeedbackPegs.svelte';
import GuessRow from './GuessRow.svelte';
import Loading from './Loading.svelte';
import Peg from './Peg.svelte';

describe('Peg', () => {
	it('renders a coloured, labelled peg', async () => {
		await render(Peg, { colour: 0 });
		const peg = page.getByRole('img', { name: 'Red (1)' });
		await expect.element(peg).toHaveTextContent('1');
		await expect.element(peg).toHaveClass(/text-white/);
	});

	it('uses dark text on light colours', async () => {
		await render(Peg, { colour: 3, size: 'lg' });
		await expect
			.element(page.getByRole('img', { name: 'Yellow (4)' }))
			.toHaveClass(/text-slate-900/);
	});

	it('renders an empty slot', async () => {
		await render(Peg, { colour: null, size: 'sm' });
		await expect
			.element(page.getByRole('img', { name: 'Empty slot' }))
			.toHaveClass(/border-dashed/);
	});

	it('renders as a button when clickable', async () => {
		const onclick = vi.fn();
		await render(Peg, { colour: 1, selected: true, label: 'Slot 1', onclick });
		const button = page.getByRole('button', { name: 'Slot 1' });
		await expect.element(button).toHaveAttribute('aria-pressed', 'true');
		await expect.element(button).toHaveClass(/ring-4/);
		await button.click();
		expect(onclick).toHaveBeenCalledOnce();
	});

	it('omits aria-pressed for plain buttons', async () => {
		await render(Peg, { colour: 1, onclick: vi.fn(), disabled: true });
		const button = page.getByRole('button', { name: 'Blue (2)' });
		await expect.element(button).not.toHaveAttribute('aria-pressed');
		await expect.element(button).toBeDisabled();
	});
});

describe('FeedbackPegs', () => {
	it('shows black, white and empty marks with a label', async () => {
		const { container } = await render(FeedbackPegs, { black: 1, white: 2, pegs: 5 });
		await expect
			.element(page.getByRole('img', { name: '1 exact, 2 wrong place' }))
			.toBeInTheDocument();
		const kinds = [...container.querySelectorAll('[data-kind]')].map((el) =>
			el.getAttribute('data-kind')
		);
		expect(kinds).toEqual(['black', 'white', 'white', 'none', 'none']);
	});

	it('lays the marks out in two rows', async () => {
		const four = await render(FeedbackPegs, { black: 2, white: 1, pegs: 4 });
		const grid4 = four.container.querySelector<HTMLElement>('[role="img"]');
		expect(grid4?.style.gridTemplateColumns).toBe('repeat(2, min-content)');
		await four.unmount();

		const five = await render(FeedbackPegs, { black: 0, white: 0, pegs: 5 });
		const grid5 = five.container.querySelector<HTMLElement>('[role="img"]');
		expect(grid5?.style.gridTemplateColumns).toBe('repeat(3, min-content)');
	});
});

describe('GuessRow', () => {
	it('shows the guess number, pegs and feedback', async () => {
		await render(GuessRow, {
			number: 3,
			turn: { colours: [0, 1, 2, 3], black: 4, white: 0 },
			pegs: 4
		});
		await expect.element(page.getByRole('listitem', { name: 'Guess 3' })).toBeInTheDocument();
		await expect.element(page.getByRole('img', { name: '4 exact' })).toBeInTheDocument();
		await expect.element(page.getByRole('img', { name: 'Green (3)' })).toBeInTheDocument();
	});
});

describe('ColourPicker', () => {
	it('offers the preset colours and reports picks', async () => {
		const onpick = vi.fn();
		await render(ColourPicker, { colours: 6, onpick });
		await expect.element(page.getByRole('button', { name: 'Orange (6)' })).toBeInTheDocument();
		await expect.element(page.getByRole('button', { name: 'Cyan (7)' })).not.toBeInTheDocument();
		await page.getByRole('button', { name: 'Green (3)' }).click();
		expect(onpick).toHaveBeenCalledWith(2);
	});

	it('can be disabled', async () => {
		await render(ColourPicker, { colours: 8, disabled: true, onpick: vi.fn() });
		await expect.element(page.getByRole('button', { name: 'Pink (8)' })).toBeDisabled();
	});
});

describe('Alert and Loading', () => {
	it('shows a message with an optional retry', async () => {
		const onretry = vi.fn();
		await render(Alert, { message: 'Oops', onretry });
		await expect.element(page.getByRole('alert').getByText('Oops')).toBeInTheDocument();
		await page.getByRole('button', { name: 'Retry' }).click();
		expect(onretry).toHaveBeenCalledOnce();
	});

	it('hides retry when not provided', async () => {
		await render(Alert, { message: 'Plain' });
		await expect.element(page.getByRole('button', { name: 'Retry' })).not.toBeInTheDocument();
	});

	it('announces loading', async () => {
		await render(Loading, { label: 'Fetching' });
		await expect.element(page.getByRole('status')).toHaveTextContent('Fetching');
	});
});
