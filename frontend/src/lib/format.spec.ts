// SPDX-License-Identifier: GPL-3.0-or-later
import { describe, expect, it } from 'vitest';
import {
	formatAverage,
	formatDateTime,
	formatDuration,
	formatOptionalDuration,
	formatPercent,
	relativeTime
} from './format.ts';

describe('formatDuration', () => {
	it.each([
		[0, '0:00'],
		[999, '0:00'],
		[61_000, '1:01'],
		[3_599_000, '59:59'],
		[3_600_000, '1:00:00'],
		[3_725_000, '1:02:05'],
		[-5_000, '0:00']
	])('%d ms -> %s', (ms, want) => {
		expect(formatDuration(ms)).toBe(want);
	});

	it('handles missing values', () => {
		expect(formatOptionalDuration(null)).toBe('—');
		expect(formatOptionalDuration(61_000)).toBe('1:01');
	});
});

describe('numbers', () => {
	it('formats percentages and averages', () => {
		expect(formatPercent(0.756)).toBe('76%');
		expect(formatPercent(0)).toBe('0%');
		expect(formatAverage(4.25)).toBe('4.3');
		expect(formatAverage(null)).toBe('—');
	});
});

describe('dates', () => {
	it('formats date-times for a locale', () => {
		expect(formatDateTime('2026-06-01T10:00:00Z', 'en-GB')).toContain('2026');
	});

	it.each([
		['2026-06-01T10:00:00Z', 'just now'],
		['2026-06-01T09:55:00Z', '5 minutes ago'],
		['2026-06-01T07:00:00Z', '3 hours ago'],
		['2026-05-30T10:00:00Z', '2 days ago'],
		['2026-05-31T10:00:00Z', 'yesterday']
	])('relativeTime(%s) = %s', (iso, want) => {
		expect(relativeTime(iso, Date.parse('2026-06-01T10:00:30Z'), 'en')).toBe(want);
	});

	it('defaults to the current time', () => {
		expect(relativeTime(new Date().toISOString())).toBe('just now');
	});
});
