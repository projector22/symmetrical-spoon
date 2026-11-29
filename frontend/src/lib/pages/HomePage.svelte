<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { ApiError, api, errorMessage } from '#lib/api/client.ts';
	import type { Difficulty, Preset, Summary } from '#lib/api/schemas.ts';
	import Alert from '#lib/components/Alert.svelte';
	import Loading from '#lib/components/Loading.svelte';
	import { formatDuration, relativeTime } from '#lib/format.ts';
	import { DIFFICULTY_LABEL, STATUS_LABEL, describePreset } from '#lib/game/rules.ts';

	let presets = $state<Preset[]>([]);
	let saved = $state<Summary[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let starting = $state<Difficulty | null>(null);
	interface Conflict {
		difficulty: Difficulty;
		gameId: number;
	}
	let conflict = $state<Conflict | null>(null);

	function maxGuesses(difficulty: Difficulty): string {
		return String(presets.find((p) => p.difficulty === difficulty)?.maxGuesses ?? '?');
	}

	async function load(): Promise<void> {
		loading = true;
		error = null;
		try {
			[presets, saved] = await Promise.all([api.presets(), api.unfinished()]);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});

	function play(id: number): Promise<void> {
		return goto(resolve('/play/[id]', { id: String(id) }));
	}

	async function start(difficulty: Difficulty): Promise<void> {
		starting = difficulty;
		error = null;
		conflict = null;
		try {
			const game = await api.createGame(difficulty);
			await play(game.id);
		} catch (err) {
			if (err instanceof ApiError && err.status === 409 && err.gameId !== undefined) {
				conflict = { difficulty, gameId: err.gameId };
			} else {
				error = errorMessage(err);
			}
		} finally {
			starting = null;
		}
	}

	async function forfeitAndStart({ difficulty, gameId }: Conflict): Promise<void> {
		conflict = null;
		try {
			await api.forfeit(gameId);
		} catch (err) {
			error = errorMessage(err);
			return;
		}
		await start(difficulty);
	}
</script>

<svelte:head><title>Play · Mastermind</title></svelte:head>

{#if loading}
	<Loading />
{:else}
	<div class="flex flex-col gap-6">
		{#if error}
			<Alert message={error} onretry={() => void load()} />
		{/if}

		{#if conflict}
			{@const c = conflict}
			<section class="card border-l-4 border-amber-400" aria-live="polite">
				<p class="font-semibold">
					You already have a saved {DIFFICULTY_LABEL[c.difficulty]} game.
				</p>
				<p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
					Resume it, or give it up (it counts as a loss) and start fresh.
				</p>
				<div class="mt-3 flex flex-wrap gap-2">
					<button type="button" class="btn-primary" onclick={() => play(c.gameId)}> Resume </button>
					<button type="button" class="btn-danger" onclick={() => forfeitAndStart(c)}>
						Give up &amp; start new
					</button>
					<button type="button" class="btn-secondary" onclick={() => (conflict = null)}>
						Cancel
					</button>
				</div>
			</section>
		{/if}

		{#if saved.length > 0}
			<section aria-labelledby="continue-heading">
				<h2 id="continue-heading" class="mb-3 text-lg font-bold">Continue</h2>
				<ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
					{#each saved as game (game.id)}
						<li class="flex items-center gap-3 card">
							<div class="min-w-0 flex-1">
								<p class="font-semibold">
									{DIFFICULTY_LABEL[game.difficulty]}
									<span class="ml-1 text-xs font-normal text-slate-500">
										{STATUS_LABEL[game.status]}
									</span>
								</p>
								<p class="text-sm text-slate-600 dark:text-slate-400">
									{game.guessCount}/{maxGuesses(game.difficulty)} guesses · {formatDuration(
										game.elapsedMs
									)}
								</p>
								<p class="text-xs text-slate-500">Last played {relativeTime(game.lastPlayedAt)}</p>
							</div>
							<a class="btn-primary" href={resolve('/play/[id]', { id: String(game.id) })}>
								Resume
							</a>
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		<section aria-labelledby="new-heading">
			<h2 id="new-heading" class="mb-3 text-lg font-bold">New game</h2>
			<ul class="grid gap-3 sm:grid-cols-3">
				{#each presets as preset (preset.difficulty)}
					<li class="flex flex-col gap-3 card">
						<div>
							<p class="text-lg font-bold">{preset.name}</p>
							<p class="text-sm text-slate-600 dark:text-slate-400">{describePreset(preset)}</p>
						</div>
						<button
							type="button"
							class="mt-auto btn-primary"
							disabled={starting !== null}
							onclick={() => start(preset.difficulty)}
						>
							{starting === preset.difficulty ? 'Starting…' : `Play ${preset.name}`}
						</button>
					</li>
				{/each}
			</ul>
		</section>
	</div>
{/if}
