// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it } from 'vitest';
import { PRESETS } from '../../test/factories.ts';
import {
	describePreset,
	draftError,
	emptyDraft,
	feedbackLabel,
	hasRepeats,
	isComplete,
	isDifficulty,
	isFinished,
	nextEmpty
} from './rules.ts';

describe('drafts', () => {
	it('creates empty drafts', () => {
		expect(emptyDraft(4)).toEqual([null, null, null, null]);
	});

	it('detects complete drafts', () => {
		expect(isComplete([0, 1, 2, 3])).toBe(true);
		expect(isComplete([0, null, 2, 3])).toBe(false);
		expect(isComplete([])).toBe(false);
	});

	it('detects repeats among filled slots only', () => {
		expect(hasRepeats([0, 1, 2, 3])).toBe(false);
		expect(hasRepeats([0, 0, null, null])).toBe(true);
		expect(hasRepeats([null, null, null])).toBe(false);
	});

	it('reports repeat violations only when repeats are disallowed', () => {
		expect(draftError([1, 1, 2, 3], PRESETS.easy)).toMatch(/only be used once on Easy/);
		expect(draftError([1, 1, 2, 3], PRESETS.classic)).toBeNull();
		expect(draftError([1, 2, null, null], PRESETS.easy)).toBeNull();
	});

	it('finds the next empty slot, wrapping around', () => {
		expect(nextEmpty([0, null, null, null], 0)).toBe(1);
		expect(nextEmpty([null, 1, 2, 3], 3)).toBe(0);
		expect(nextEmpty([null, 1, null, 3], 2)).toBe(0);
		expect(nextEmpty([0, 1, 2, 3], 1)).toBe(-1);
	});
});

describe('labels', () => {
	it('describes feedback', () => {
		expect(feedbackLabel(0, 0)).toBe('No matches');
		expect(feedbackLabel(2, 0)).toBe('2 exact');
		expect(feedbackLabel(0, 3)).toBe('3 wrong place');
		expect(feedbackLabel(1, 2)).toBe('1 exact, 2 wrong place');
	});

	it('describes presets', () => {
		expect(describePreset(PRESETS.easy)).toBe('4 pegs · 6 colours · no repeats · 10 guesses');
		expect(describePreset(PRESETS.hard)).toContain('repeats allowed');
	});

	it('knows finished statuses', () => {
		expect(isFinished('won')).toBe(true);
		expect(isFinished('lost')).toBe(true);
		expect(isFinished('forfeited')).toBe(true);
		expect(isFinished('paused')).toBe(false);
		expect(isFinished('in_progress')).toBe(false);
	});

	it('validates difficulty strings', () => {
		expect(isDifficulty('hard')).toBe(true);
		expect(isDifficulty('extreme')).toBe(false);
		expect(isDifficulty(null)).toBe(false);
	});
});
