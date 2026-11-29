// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it } from 'vitest';
import { PEG_COLOURS, pegColour } from './colours.ts';

describe('peg colours', () => {
	it('provides eight distinct, numbered colours', () => {
		expect(PEG_COLOURS).toHaveLength(8);
		expect(new Set(PEG_COLOURS.map((c) => c.name)).size).toBe(8);
		expect(PEG_COLOURS.map((c) => c.label)).toEqual(['1', '2', '3', '4', '5', '6', '7', '8']);
	});

	it('looks colours up by index', () => {
		expect(pegColour(0)).toMatchObject({ name: 'Red', css: 'var(--color-peg-1)' });
		expect(pegColour(3).lightBackground).toBe(true);
	});

	it('rejects out-of-range indexes', () => {
		expect(() => pegColour(8)).toThrow(RangeError);
		expect(() => pegColour(-1)).toThrow(RangeError);
	});
});
