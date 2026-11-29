<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
</script>

<div class="mx-auto mt-8 max-w-sm card text-center">
	<h1 class="text-2xl font-bold">
		{page.status === 404 ? 'Page not found' : 'Something went wrong'}
	</h1>
	{#if page.error && page.status !== 404}
		<p class="mt-2 text-slate-600 dark:text-slate-400">{page.error.message}</p>
	{/if}
	<a class="mt-4 btn-primary" href={resolve('/')}>Back home</a>
</div>
