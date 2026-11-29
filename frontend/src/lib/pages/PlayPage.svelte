<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { onDestroy, onMount } from 'svelte';
	import { ApiError, api, errorMessage } from '#lib/api/client.ts';
	import Alert from '#lib/components/Alert.svelte';
	import Board from '#lib/components/Board.svelte';
	import ColourPicker from '#lib/components/ColourPicker.svelte';
	import GameOverDialog from '#lib/components/GameOverDialog.svelte';
	import Loading from '#lib/components/Loading.svelte';
	import Timer from '#lib/components/Timer.svelte';
	import { GameController } from '#lib/game/controller.svelte.ts';
	import { describePreset, isFinished } from '#lib/game/rules.ts';

	interface Props {
		id: number;
		/** Heartbeat interval; must stay well below the server's stale cap (90s). */
		heartbeatMs?: number;
	}

	let { id, heartbeatMs = 30_000 }: Props = $props();

	let controller = $state<GameController | null>(null);
	let loadError = $state<string | null>(null);
	let confirmingForfeit = $state(false);

	async function load(): Promise<void> {
		loadError = null;
		if (!Number.isSafeInteger(id) || id < 1) {
			loadError = 'Game not found.';
			return;
		}
		try {
			let game = await api.game(id);
			// Opening a saved game resumes its clock; resuming a running game
			// also drops any idle time since the last heartbeat.
			if (!isFinished(game.status)) game = await api.resume(id);
			controller = new GameController(game);
		} catch (err) {
			loadError = errorMessage(err);
		}
	}

	onMount(() => {
		void load();
	});

	// Keep the server informed while the clock runs.
	$effect(() => {
		const c = controller;
		if (!c?.game.running) return;
		const handle = setInterval(() => void c.heartbeat(), heartbeatMs);
		return () => {
			clearInterval(handle);
		};
	});

	// Auto-save when the tab is hidden or closed, and resume on return.
	$effect(() => {
		const c = controller;
		if (c === null) return;
		const saveNow = (): void => {
			if (c.game.status === 'in_progress') api.pauseBeacon(c.game.id);
		};
		const onVisibility = (): void => {
			if (document.visibilityState === 'hidden') saveNow();
			else if (!c.finished) void c.resume();
		};
		document.addEventListener('visibilitychange', onVisibility);
		window.addEventListener('pagehide', saveNow);
		return () => {
			document.removeEventListener('visibilitychange', onVisibility);
			window.removeEventListener('pagehide', saveNow);
		};
	});

	// Navigating elsewhere in the app also saves the game.
	onDestroy(() => {
		if (controller?.game.status === 'in_progress') api.pauseBeacon(controller.game.id);
	});

	async function saveAndExit(): Promise<void> {
		if (controller && (await controller.pause())) await goto(resolve('/'));
	}

	async function forfeit(): Promise<void> {
		confirmingForfeit = false;
		await controller?.forfeit();
	}

	async function playAgain(c: GameController): Promise<void> {
		try {
			const next = await api.createGame(c.preset.difficulty);
			await goto(resolve('/play/[id]', { id: String(next.id) }));
		} catch (err) {
			if (err instanceof ApiError && err.gameId !== undefined) {
				await goto(resolve('/play/[id]', { id: String(err.gameId) }));
			} else {
				c.error = errorMessage(err);
			}
		}
	}

	// Keyboard play: digits pick colours, Backspace clears, Enter submits.
	function onKeydown(event: KeyboardEvent): void {
		const c = controller;
		if (c === null || !c.canEdit || event.ctrlKey || event.metaKey || event.altKey) return;
		const digit = Number.parseInt(event.key, 10);
		if (digit >= 1 && digit <= c.preset.colours) {
			c.pick(digit - 1);
		} else if (event.key === 'Backspace') {
			c.clearSlot(c.selected);
		} else if (event.key === 'Enter' && c.canSubmit) {
			event.preventDefault();
			void c.submit();
		}
	}
</script>

<svelte:head><title>Game · Mastermind</title></svelte:head>
<svelte:window onkeydown={onKeydown} />

{#if loadError !== null}
	<div class="flex flex-col gap-4">
		<Alert message={loadError} onretry={() => void load()} />
		<a class="btn-secondary self-start" href={resolve('/')}>Back home</a>
	</div>
{:else if controller === null}
	<Loading label="Loading game…" />
{:else}
	{@const c = controller}
	<div class="mx-auto flex max-w-xl flex-col gap-4">
		<header class="flex items-center gap-3">
			<div class="min-w-0 flex-1">
				<h1 class="text-xl font-bold">{c.preset.name}</h1>
				<p class="truncate text-xs text-slate-500">{describePreset(c.preset)}</p>
			</div>
			<Timer elapsed={(now: number) => c.elapsedMs(now)} running={c.game.running} />
		</header>

		<Board controller={c} />

		{#if !c.finished}
			<section class="flex flex-col gap-4 card" aria-label="Controls">
				<ColourPicker
					colours={c.preset.colours}
					disabled={!c.canEdit}
					onpick={(colour: number) => {
						c.pick(colour);
					}}
				/>

				{#if c.validationError}
					<p class="text-center text-sm text-amber-700 dark:text-amber-400" role="status">
						{c.validationError}
					</p>
				{/if}

				<div class="grid grid-cols-2 gap-3">
					<button
						type="button"
						class="btn-secondary"
						disabled={!c.canEdit}
						onclick={() => {
							c.clearAll();
						}}
					>
						Clear
					</button>
					<button
						type="button"
						class="btn-primary"
						disabled={!c.canSubmit}
						onclick={() => c.submit()}
					>
						{c.busy ? 'Checking…' : 'Submit guess'}
					</button>
				</div>
			</section>

			<div class="flex flex-wrap justify-between gap-3">
				<button type="button" class="btn-secondary" disabled={c.busy} onclick={saveAndExit}>
					Save &amp; exit
				</button>
				{#if confirmingForfeit}
					<div class="flex gap-2" role="group" aria-label="Confirm giving up">
						<button type="button" class="btn-danger" onclick={forfeit}>Yes, give up</button>
						<button type="button" class="btn-secondary" onclick={() => (confirmingForfeit = false)}>
							Keep playing
						</button>
					</div>
				{:else}
					<button
						type="button"
						class="btn-secondary"
						disabled={c.busy}
						onclick={() => (confirmingForfeit = true)}
					>
						Give up
					</button>
				{/if}
			</div>
		{/if}

		{#if c.error}
			<Alert message={c.error} />
		{/if}
	</div>

	{#if c.finished}
		<GameOverDialog
			game={c.game}
			onplayagain={() => void playAgain(c)}
			onhome={() => void goto(resolve('/'))}
		/>
	{/if}
{/if}
