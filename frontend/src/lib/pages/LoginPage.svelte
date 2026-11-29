<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import AuthForm from '#lib/components/AuthForm.svelte';
	import { session } from '#lib/session.svelte.ts';

	async function login(username: string, password: string): Promise<void> {
		await session.login(username, password);
		await goto(resolve('/'));
	}
</script>

<svelte:head><title>Sign in · Mastermind</title></svelte:head>

<div class="pt-8">
	<AuthForm mode="login" showSwitch={session.allowSignup} onsubmit={login} />
</div>
