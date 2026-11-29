// SPDX-License-Identifier: GPL-3.0-or-later

/** Display information for a peg colour. Colour indexes start at 0. */
export interface PegColour {
	readonly index: number;
	readonly name: string;
	/** CSS colour value, backed by the theme variables in app.css. */
	readonly css: string;
	/** Short label shown on the peg so colour is never the only cue. */
	readonly label: string;
	/** Whether the label needs dark text for contrast. */
	readonly lightBackground: boolean;
}

const definitions: readonly [string, boolean][] = [
	['Red', false],
	['Blue', false],
	['Green', false],
	['Yellow', true],
	['Purple', false],
	['Orange', false],
	['Cyan', true],
	['Pink', false]
];

export const PEG_COLOURS: readonly PegColour[] = definitions.map(([name, lightBackground], i) => ({
	index: i,
	name,
	css: `var(--color-peg-${i + 1})`,
	label: String(i + 1),
	lightBackground
}));

/** Returns the colour for an index, throwing if it is out of range. */
export function pegColour(index: number): PegColour {
	const colour = PEG_COLOURS[index];
	if (colour === undefined) {
		throw new RangeError(`no peg colour ${index}`);
	}
	return colour;
}
