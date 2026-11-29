<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { errorMessage } from '#lib/api/client.ts';

	interface Props {
		mode: 'login' | 'signup';
		/** Whether to offer a link to the other mode. */
		showSwitch?: boolean;
		onsubmit: (username: string, password: string) => Promise<void>;
	}

	let { mode, showSwitch = true, onsubmit }: Props = $props();

	let username = $state('');
	let password = $state('');
	let busy = $state(false);
	let error = $state<string | null>(null);

	const isSignup = $derived(mode === 'signup');
	const title = $derived(isSignup ? 'Create an account' : 'Sign in');

	// Mirrors backend/internal/auth validation for instant feedback.
	const usernameRule = /^[A-Za-z0-9_-]{3,24}$/;

	function validate(): string | null {
		if (!isSignup) return null;
		if (!usernameRule.test(username)) {
			return "Usernames are 3–24 characters: letters, numbers, '_' or '-'.";
		}
		const bytes = new TextEncoder().encode(password).length;
		if (bytes < 8 || bytes > 72) return 'Passwords must be 8–72 characters.';
		return null;
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		error = validate();
		if (error !== null) return;
		busy = true;
		try {
			await onsubmit(username.trim(), password);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}
</script>

<form class="mx-auto flex w-full max-w-sm flex-col gap-4 card" onsubmit={submit} novalidate>
	<h1 class="text-2xl font-bold">{title}</h1>

	<label class="flex flex-col gap-1">
		<span class="text-sm font-medium">Username</span>
		<input
			class="input"
			name="username"
			autocomplete="username"
			autocapitalize="none"
			spellcheck="false"
			required
			bind:value={username}
		/>
	</label>

	<label class="flex flex-col gap-1">
		<span class="text-sm font-medium">Password</span>
		<input
			class="input"
			name="password"
			type="password"
			autocomplete={isSignup ? 'new-password' : 'current-password'}
			required
			bind:value={password}
		/>
	</label>

	{#if error}
		<p
			class="rounded-lg bg-rose-50 p-3 text-sm text-rose-700 dark:bg-rose-950 dark:text-rose-200"
			role="alert"
		>
			{error}
		</p>
	{/if}

	<button class="btn-primary" type="submit" disabled={busy}>
		{busy ? 'Please wait…' : isSignup ? 'Sign up' : 'Sign in'}
	</button>

	{#if showSwitch}
		<p class="text-center text-sm text-slate-600 dark:text-slate-400">
			{#if isSignup}
				Already have an account? <a
					class="font-semibold text-indigo-600 dark:text-indigo-400"
					href={resolve('/login')}
				>
					Sign in
				</a>
			{:else}
				New here? <a
					class="font-semibold text-indigo-600 dark:text-indigo-400"
					href={resolve('/signup')}
				>
					Create an account
				</a>
			{/if}
		</p>
	{/if}
</form>
