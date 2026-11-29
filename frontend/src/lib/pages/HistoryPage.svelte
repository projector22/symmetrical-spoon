<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { api, errorMessage } from '#lib/api/client.ts';
	import type { Summary } from '#lib/api/schemas.ts';
	import Alert from '#lib/components/Alert.svelte';
	import Loading from '#lib/components/Loading.svelte';
	import { formatDateTime, formatDuration } from '#lib/format.ts';
	import { DIFFICULTY_LABEL, STATUS_LABEL } from '#lib/game/rules.ts';

	interface Props {
		pageSize?: number;
	}

	let { pageSize = 20 }: Props = $props();

	let items = $state<Summary[]>([]);
	let total = $state(0);
	let loading = $state(true);
	let loadingMore = $state(false);
	let error = $state<string | null>(null);

	async function fetchPage(offset: number): Promise<void> {
		error = null;
		try {
			const page = await api.history(pageSize, offset);
			items = offset === 0 ? page.items : [...items, ...page.items];
			total = page.total;
		} catch (err) {
			error = errorMessage(err);
		}
	}

	async function loadMore(): Promise<void> {
		loadingMore = true;
		await fetchPage(items.length);
		loadingMore = false;
	}

	onMount(async () => {
		await fetchPage(0);
		loading = false;
	});

	const badge: Record<Summary['status'], string> = {
		won: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300',
		lost: 'bg-rose-100 text-rose-800 dark:bg-rose-950 dark:text-rose-300',
		forfeited: 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300',
		paused: '',
		in_progress: ''
	};
</script>

<svelte:head><title>History · Mastermind</title></svelte:head>

<h1 class="mb-4 text-2xl font-bold">History</h1>

{#if loading}
	<Loading />
{:else}
	{#if error}
		<div class="mb-4"><Alert message={error} onretry={() => void fetchPage(items.length)} /></div>
	{/if}

	{#if items.length === 0}
		{#if !error}
			<p class="card text-center text-slate-600 dark:text-slate-400">
				No finished games yet. <a class="font-semibold text-indigo-600" href={resolve('/')}>
					Play one!
				</a>
			</p>
		{/if}
	{:else}
		<p class="mb-2 text-sm text-slate-500">{total} {total === 1 ? 'game' : 'games'}</p>
		<ul class="flex flex-col gap-2">
			{#each items as game (game.id)}
				<li>
					<a
						href={resolve('/play/[id]', { id: String(game.id) })}
						class="flex items-center gap-3 card hover:ring-indigo-300"
					>
						<span class={['rounded-full px-2 py-0.5 text-xs font-semibold', badge[game.status]]}>
							{STATUS_LABEL[game.status]}
						</span>
						<span class="font-medium">{DIFFICULTY_LABEL[game.difficulty]}</span>
						<span class="ml-auto text-right text-sm text-slate-600 dark:text-slate-400">
							{game.guessCount}
							{game.guessCount === 1 ? 'guess' : 'guesses'} · {formatDuration(game.elapsedMs)}
							<span class="block text-xs text-slate-500">
								{game.finishedAt ? formatDateTime(game.finishedAt) : ''}
							</span>
						</span>
					</a>
				</li>
			{/each}
		</ul>
		{#if items.length < total}
			<button
				type="button"
				class="mt-4 btn-secondary w-full"
				disabled={loadingMore}
				onclick={loadMore}
			>
				{loadingMore ? 'Loading…' : 'Load more'}
			</button>
		{/if}
	{/if}
{/if}
