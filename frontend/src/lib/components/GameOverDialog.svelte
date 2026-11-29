<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import type { Game } from '#lib/api/schemas.ts';
	import { formatDuration } from '#lib/format.ts';
	import Peg from './Peg.svelte';

	interface Props {
		game: Game;
		onplayagain: () => void;
		onhome: () => void;
	}

	let { game, onplayagain, onhome }: Props = $props();

	function open(node: HTMLDialogElement): void {
		node.showModal();
	}

	const title = $derived(
		game.status === 'won'
			? 'Code cracked!'
			: game.status === 'lost'
				? 'Out of guesses'
				: 'You gave up'
	);
	const guesses = $derived(game.turns.length);
	const summary = $derived(
		game.status === 'won'
			? `Solved in ${guesses} ${guesses === 1 ? 'guess' : 'guesses'} and ${formatDuration(game.elapsedMs)}.`
			: 'Better luck next time. The secret was:'
	);
</script>

<dialog
	{@attach open}
	class="m-auto w-[min(24rem,calc(100%-2rem))] rounded-2xl bg-white p-6 text-slate-900 shadow-xl backdrop:bg-slate-950/60 dark:bg-slate-900 dark:text-slate-100"
	aria-labelledby="game-over-title"
	oncancel={(e) => {
		e.preventDefault();
		onhome();
	}}
>
	<h2 id="game-over-title" class="text-center text-2xl font-bold">{title}</h2>
	<p class="mt-2 text-center text-slate-600 dark:text-slate-400">{summary}</p>
	{#if game.secret}
		<div class="mt-4 flex justify-center gap-2" aria-label="Secret code">
			{#each game.secret as colour, i (i)}
				<Peg {colour} />
			{/each}
		</div>
	{/if}
	<div class="mt-6 grid grid-cols-2 gap-3">
		<button type="button" class="btn-secondary" onclick={onhome}>Home</button>
		<button type="button" class="btn-primary" onclick={onplayagain}>Play again</button>
	</div>
</dialog>
