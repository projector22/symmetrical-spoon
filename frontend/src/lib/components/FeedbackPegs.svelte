<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { feedbackLabel } from '#lib/game/rules.ts';

	interface Props {
		black: number;
		white: number;
		pegs: number;
	}

	let { black, white, pegs }: Props = $props();

	type Kind = 'black' | 'white' | 'none';
	const marks = $derived<Kind[]>(
		Array.from({ length: pegs }, (_, i) =>
			i < black ? 'black' : i < black + white ? 'white' : 'none'
		)
	);
	const label = $derived(feedbackLabel(black, white));
	// Two rows, like the physical board: 2×2 for four pegs, 3 + 2 for five.
	const columns = $derived(Math.ceil(pegs / 2));
</script>

<div
	class="grid w-fit gap-1"
	style:grid-template-columns={`repeat(${String(columns)}, min-content)`}
	role="img"
	aria-label={label}
	title={label}
>
	{#each marks as kind, i (i)}
		<span
			data-kind={kind}
			class={[
				'size-3 rounded-full',
				kind === 'black' && 'bg-slate-900 dark:bg-white',
				kind === 'white' && 'bg-white ring-1 ring-slate-500 dark:bg-slate-500 dark:ring-slate-300',
				kind === 'none' && 'bg-slate-200 dark:bg-slate-800'
			]}
		></span>
	{/each}
</div>
