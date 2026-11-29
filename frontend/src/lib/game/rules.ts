// SPDX-License-Identifier: GPL-3.0-or-later
//
// Client-side helpers for building a guess. The server remains the authority
// on validity and scoring; these exist only to give instant feedback.
import type { Difficulty, Preset, Status } from '#lib/api/schemas.ts';

/** A guess being composed: null marks an empty slot. */
export type Draft = (number | null)[];

export function emptyDraft(pegs: number): Draft {
	return Array.from({ length: pegs }, () => null);
}

export function isComplete(draft: Draft): draft is number[] {
	return draft.length > 0 && draft.every((c) => c !== null);
}

export function hasRepeats(draft: Draft): boolean {
	const filled = draft.filter((c) => c !== null);
	return new Set(filled).size !== filled.length;
}

/** A message describing why the draft cannot be submitted, or null. */
export function draftError(draft: Draft, preset: Preset): string | null {
	if (!preset.allowRepeats && hasRepeats(draft)) {
		return `Each colour can only be used once on ${preset.name}.`;
	}
	return null;
}

/** The next empty slot after `from` (wrapping), or -1 when the draft is full. */
export function nextEmpty(draft: Draft, from: number): number {
	for (let step = 1; step <= draft.length; step++) {
		const i = (from + step) % draft.length;
		if (draft[i] === null) return i;
	}
	return -1;
}

export function feedbackLabel(black: number, white: number): string {
	if (black === 0 && white === 0) return 'No matches';
	const parts: string[] = [];
	if (black > 0) parts.push(`${black} exact`);
	if (white > 0) parts.push(`${white} wrong place`);
	return parts.join(', ');
}

export function isFinished(status: Status): boolean {
	return status === 'won' || status === 'lost' || status === 'forfeited';
}

export const STATUS_LABEL: Record<Status, string> = {
	in_progress: 'In progress',
	paused: 'Saved',
	won: 'Won',
	lost: 'Lost',
	forfeited: 'Gave up'
};

export const DIFFICULTY_LABEL: Record<Difficulty, string> = {
	easy: 'Easy',
	classic: 'Classic',
	hard: 'Hard'
};

export const DIFFICULTIES: readonly Difficulty[] = ['easy', 'classic', 'hard'];

export function isDifficulty(value: string | null): value is Difficulty {
	return value !== null && (DIFFICULTIES as readonly string[]).includes(value);
}

export function describePreset(p: Preset): string {
	const repeats = p.allowRepeats ? 'repeats allowed' : 'no repeats';
	return `${p.pegs} pegs · ${p.colours} colours · ${repeats} · ${p.maxGuesses} guesses`;
}
