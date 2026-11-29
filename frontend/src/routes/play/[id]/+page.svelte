<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { page } from '$app/state';
	import PlayPage from '#lib/pages/PlayPage.svelte';

	const id = $derived(Number(page.params.id));
</script>

<!-- Re-mount when moving between games (e.g. "Play again"). -->
{#key id}
	<PlayPage {id} />
{/key}
