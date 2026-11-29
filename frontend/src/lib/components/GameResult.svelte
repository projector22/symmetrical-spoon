<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import type { Game } from '#lib/api/schemas.ts';
	import { formatDuration } from '#lib/format.ts';

	interface Props {
		game: Game;
		onplayagain: () => void;
		onhome: () => void;
	}

	let { game, onplayagain, onhome }: Props = $props();

	// Bring the result into view and announce it, without hiding the board.
	function reveal(node: HTMLHeadingElement): void {
		node.focus({ preventScroll: true });
		node.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
	}

	const won = $derived(game.status === 'won');
	const title = $derived(
		won ? 'Code cracked!' : game.status === 'lost' ? 'Out of guesses' : 'You gave up'
	);
	const guesses = $derived(game.turns.length);
	const summary = $derived(
		won
			? `Solved in ${String(guesses)} ${guesses === 1 ? 'guess' : 'guesses'} and ${formatDuration(game.elapsedMs)}.`
			: game.secret
				? 'Better luck next time. The secret code is shown under your guesses.'
				: 'Better luck next time.'
	);
</script>

<section
	class={[
		'card text-center',
		'border-t-4',
		won ? 'border-emerald-500' : 'border-slate-400 dark:border-slate-600'
	]}
	aria-labelledby="game-result-title"
>
	<h2 id="game-result-title" class="text-2xl font-bold outline-none" tabindex="-1" {@attach reveal}>
		{title}
	</h2>
	<p class="mt-2 text-slate-600 dark:text-slate-400">{summary}</p>
	<div class="mt-5 grid grid-cols-2 gap-3">
		<button type="button" class="btn-secondary" onclick={onhome}>Home</button>
		<button type="button" class="btn-primary" onclick={onplayagain}>Play again</button>
	</div>
</section>
