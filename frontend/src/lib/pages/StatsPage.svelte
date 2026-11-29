<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorMessage } from '#lib/api/client.ts';
	import type { Stats } from '#lib/api/schemas.ts';
	import Alert from '#lib/components/Alert.svelte';
	import Loading from '#lib/components/Loading.svelte';
	import { formatAverage, formatOptionalDuration, formatPercent } from '#lib/format.ts';
	import { DIFFICULTY_LABEL } from '#lib/game/rules.ts';

	let stats = $state<Stats | null>(null);
	let error = $state<string | null>(null);

	async function load(): Promise<void> {
		error = null;
		try {
			stats = await api.stats();
		} catch (err) {
			error = errorMessage(err);
		}
	}

	onMount(() => {
		void load();
	});

	function summarise(all: Stats): { played: number; won: number; rate: number } {
		const played = all.reduce((n, s) => n + s.played, 0);
		const won = all.reduce((n, s) => n + s.won, 0);
		return { played, won, rate: played === 0 ? 0 : won / played };
	}
</script>

<svelte:head><title>Stats · Mastermind</title></svelte:head>

<h1 class="mb-4 text-2xl font-bold">Your stats</h1>

{#if error}
	<Alert message={error} onretry={() => void load()} />
{:else if stats === null}
	<Loading />
{:else}
	{@const totals = summarise(stats)}
	<p class="mb-4 text-slate-600 dark:text-slate-400">
		{totals.played}
		{totals.played === 1 ? 'game' : 'games'} played · {totals.won} won · {formatPercent(
			totals.rate
		)} win rate
	</p>
	<div class="grid gap-3 sm:grid-cols-3">
		{#each stats as s (s.difficulty)}
			<section class="card" aria-labelledby={`stats-${s.difficulty}`}>
				<h2 id={`stats-${s.difficulty}`} class="text-lg font-bold">
					{DIFFICULTY_LABEL[s.difficulty]}
				</h2>
				{#if s.played === 0}
					<p class="mt-2 text-sm text-slate-500">Not played yet.</p>
				{:else}
					<dl class="mt-2 grid grid-cols-2 gap-x-4 gap-y-1 text-sm">
						<dt class="text-slate-500">Played</dt>
						<dd class="text-right font-medium tabular-nums">{s.played}</dd>
						<dt class="text-slate-500">Won / lost</dt>
						<dd class="text-right font-medium tabular-nums">{s.won} / {s.lost}</dd>
						<dt class="text-slate-500">Win rate</dt>
						<dd class="text-right font-medium tabular-nums">{formatPercent(s.winRate)}</dd>
						<dt class="text-slate-500">Avg guesses</dt>
						<dd class="text-right font-medium tabular-nums">{formatAverage(s.avgGuesses)}</dd>
						<dt class="text-slate-500">Best time</dt>
						<dd class="text-right font-medium tabular-nums">{formatOptionalDuration(s.bestMs)}</dd>
						<dt class="text-slate-500">Avg time</dt>
						<dd class="text-right font-medium tabular-nums">{formatOptionalDuration(s.avgMs)}</dd>
					</dl>
				{/if}
			</section>
		{/each}
	</div>
	<p class="mt-4 text-xs text-slate-500">Averages and times count won games only.</p>
{/if}
