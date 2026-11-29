<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import type { GameController } from '#lib/game/controller.svelte.ts';
	import GuessRow from './GuessRow.svelte';
	import Peg from './Peg.svelte';

	interface Props {
		controller: GameController;
	}

	let { controller }: Props = $props();

	const game = $derived(controller.game);
</script>

<div class="flex flex-col gap-2 card">
	{#if game.turns.length === 0}
		<p class="py-4 text-center text-sm text-slate-500">
			Make your first guess. Black pegs mean the right colour in the right place; white pegs mean
			the right colour in the wrong place.
		</p>
	{:else}
		<ol class="flex flex-col gap-1" aria-label="Guesses">
			{#each game.turns as turn, i (i)}
				<GuessRow number={i + 1} {turn} pegs={game.preset.pegs} />
			{/each}
		</ol>
	{/if}

	{#if game.secret}
		<!-- Same column layout as GuessRow so the code lines up under each guess. -->
		<div
			class="flex items-center gap-3 rounded-xl border-t-2 border-dashed border-slate-300 px-2 pt-2.5 pb-1.5 dark:border-slate-700"
			role="group"
			aria-label="Secret code"
		>
			<span class="w-5" aria-hidden="true"></span>
			<div class="flex gap-1.5">
				{#each game.secret as colour, i (i)}
					<Peg {colour} size="sm" />
				{/each}
			</div>
			<span class="ml-auto text-xs font-semibold tracking-wide text-slate-500 uppercase">
				Secret
			</span>
		</div>
	{/if}

	{#if game.status === 'in_progress'}
		<div
			class="flex items-center gap-3 rounded-xl bg-indigo-50 px-2 py-2 dark:bg-indigo-950/40"
			role="group"
			aria-label="Your next guess"
		>
			<span class="w-5 text-right text-xs text-slate-500 tabular-nums">
				{game.turns.length + 1}
			</span>
			<div class="flex gap-2">
				{#each controller.draft as colour, i (i)}
					<Peg
						{colour}
						selected={controller.selected === i}
						disabled={!controller.canEdit}
						label={`Slot ${i + 1}: ${colour === null ? 'empty' : `colour ${colour + 1}`}`}
						onclick={() => {
							if (colour !== null && controller.selected === i) controller.clearSlot(i);
							else controller.selectSlot(i);
						}}
					/>
				{/each}
			</div>
			<span class="ml-auto text-xs text-slate-500">{controller.guessesLeft} left</span>
		</div>
	{/if}
</div>
