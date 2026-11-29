<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import type { Turn } from '#lib/api/schemas.ts';
	import FeedbackPegs from './FeedbackPegs.svelte';
	import Peg from './Peg.svelte';

	interface Props {
		number: number;
		turn: Turn;
		pegs: number;
	}

	let { number, turn, pegs }: Props = $props();
</script>

<li class="flex items-center gap-3 rounded-xl px-2 py-1.5" aria-label={`Guess ${number}`}>
	<span class="w-5 text-right text-xs text-slate-500 tabular-nums">{number}</span>
	<div class="flex gap-1.5">
		{#each turn.colours as colour, i (i)}
			<Peg {colour} size="sm" />
		{/each}
	</div>
	<div class="ml-auto">
		<FeedbackPegs black={turn.black} white={turn.white} {pegs} />
	</div>
</li>
