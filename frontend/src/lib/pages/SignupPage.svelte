<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import AuthForm from '#lib/components/AuthForm.svelte';
	import { session } from '#lib/session.svelte.ts';

	async function signup(username: string, password: string): Promise<void> {
		await session.signup(username, password);
		await goto(resolve('/'));
	}
</script>

<svelte:head><title>Sign up · Mastermind</title></svelte:head>

<div class="pt-8">
	{#if session.allowSignup}
		<AuthForm mode="signup" onsubmit={signup} />
	{:else}
		<div class="mx-auto max-w-sm card text-center">
			<h1 class="text-xl font-bold">Sign-up is closed</h1>
			<p class="mt-2 text-slate-600 dark:text-slate-400">
				This server is not accepting new accounts. Ask the owner for one.
			</p>
			<a class="mt-4 btn-primary" href={resolve('/login')}>Sign in</a>
		</div>
	{/if}
</div>
