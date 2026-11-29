<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import Alert from '#lib/components/Alert.svelte';
	import Loading from '#lib/components/Loading.svelte';
	import NavBar from '#lib/components/NavBar.svelte';
	import { session } from '#lib/session.svelte.ts';

	interface Props {
		pathname: string;
		children: Snippet;
	}

	let { pathname, children }: Props = $props();

	const publicPaths = ['/login', '/signup'];
	const isPublic = $derived(publicPaths.includes(pathname));
	const allowed = $derived(
		session.ready && (isPublic ? session.user === null : session.user !== null)
	);

	onMount(() => {
		void session.init();
	});

	// Route guard: signed-out users may only see public pages, and signed-in
	// users are sent home from them.
	$effect(() => {
		if (!session.ready || session.error !== null) return;
		if (session.user === null && !isPublic) {
			void goto(resolve('/login'), { replace: true });
		} else if (session.user !== null && isPublic) {
			void goto(resolve('/'), { replace: true });
		}
	});

	async function logout(): Promise<void> {
		try {
			await session.logout();
		} catch {
			session.user = null;
		}
		await goto(resolve('/login'));
	}
</script>

{#if session.user && !isPublic}
	<NavBar user={session.user} {pathname} onlogout={logout} />
{/if}

<main class="mx-auto w-full max-w-5xl px-4 pt-4 pb-24 md:pb-10">
	{#if session.error !== null}
		<Alert message={session.error} onretry={() => void session.init()} />
	{:else if allowed}
		{@render children()}
	{:else}
		<Loading />
	{/if}
</main>
