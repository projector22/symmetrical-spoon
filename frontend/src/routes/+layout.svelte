<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import type { Snippet } from 'svelte';
	import AppShell from '#lib/pages/AppShell.svelte';

	let { children }: { children: Snippet } = $props();
</script>

<AppShell pathname={page.url.pathname}>
	{@render children()}
</AppShell>
