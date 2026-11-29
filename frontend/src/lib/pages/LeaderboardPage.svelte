<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { api, errorMessage } from '#lib/api/client.ts';
	import type { Difficulty, Leaderboard } from '#lib/api/schemas.ts';
	import Alert from '#lib/components/Alert.svelte';
	import Loading from '#lib/components/Loading.svelte';
	import { formatAverage, formatOptionalDuration, formatPercent } from '#lib/format.ts';
	import { DIFFICULTIES, DIFFICULTY_LABEL } from '#lib/game/rules.ts';
	import { session } from '#lib/session.svelte.ts';

	let difficulty = $state<Difficulty>('classic');
	let board = $state<Leaderboard | null>(null);
	let error = $state<string | null>(null);

	async function load(d: Difficulty): Promise<void> {
		board = null;
		error = null;
		try {
			const result = await api.leaderboard(d);
			if (d === difficulty) board = result; // ignore stale responses
		} catch (err) {
			error = errorMessage(err);
		}
	}

	$effect(() => {
		void load(difficulty);
	});
</script>

<svelte:head><title>Leaderboard · Mastermind</title></svelte:head>

<h1 class="mb-4 text-2xl font-bold">Leaderboard</h1>

<div
	class="mb-4 inline-flex rounded-xl bg-slate-200 p-1 dark:bg-slate-800"
	role="tablist"
	aria-label="Difficulty"
>
	{#each DIFFICULTIES as d (d)}
		<button
			type="button"
			role="tab"
			aria-selected={difficulty === d}
			class={[
				'rounded-lg px-4 py-2 text-sm font-semibold',
				difficulty === d
					? 'bg-white shadow dark:bg-slate-950'
					: 'text-slate-600 dark:text-slate-400'
			]}
			onclick={() => (difficulty = d)}
		>
			{DIFFICULTY_LABEL[d]}
		</button>
	{/each}
</div>

{#if error}
	<Alert message={error} onretry={() => void load(difficulty)} />
{:else if board === null}
	<Loading />
{:else if board.rows.length === 0}
	<p class="card text-center text-slate-600 dark:text-slate-400">
		Nobody has finished {board.minGames}
		{DIFFICULTY_LABEL[board.difficulty]} games yet.
	</p>
{:else}
	<div class="overflow-x-auto card p-0">
		<table class="w-full text-sm">
			<thead class="text-left text-xs text-slate-500 uppercase">
				<tr>
					<th class="p-3">#</th>
					<th class="p-3">Player</th>
					<th class="p-3 text-right">Wins</th>
					<th class="hidden p-3 text-right sm:table-cell">Played</th>
					<th class="p-3 text-right">Win %</th>
					<th class="p-3 text-right">Avg guesses</th>
					<th class="hidden p-3 text-right sm:table-cell">Best time</th>
				</tr>
			</thead>
			<tbody>
				{#each board.rows as row (row.username)}
					<tr
						class={[
							'border-t border-slate-100 dark:border-slate-800',
							row.username === session.user?.username &&
								'bg-indigo-50 font-semibold dark:bg-indigo-950/40'
						]}
					>
						<td class="p-3 tabular-nums">{row.rank}</td>
						<td class="p-3">{row.username}</td>
						<td class="p-3 text-right tabular-nums">{row.won}</td>
						<td class="hidden p-3 text-right tabular-nums sm:table-cell">{row.played}</td>
						<td class="p-3 text-right tabular-nums">{formatPercent(row.winRate)}</td>
						<td class="p-3 text-right tabular-nums">{formatAverage(row.avgGuesses)}</td>
						<td class="hidden p-3 text-right tabular-nums sm:table-cell">
							{formatOptionalDuration(row.bestMs)}
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
	<p class="mt-3 text-xs text-slate-500">
		Players need at least {board.minGames} finished games. Ranked by wins, then fewest average guesses,
		then fastest average time.
	</p>
{/if}
