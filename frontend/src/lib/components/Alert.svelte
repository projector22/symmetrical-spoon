<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	interface Props {
		message: string;
		onretry?: () => void;
	}

	let { message, onretry }: Props = $props();
</script>

<div
	class="flex items-center gap-3 rounded-xl bg-rose-50 p-3 text-sm text-rose-800 dark:bg-rose-950 dark:text-rose-200"
	role="alert"
>
	<span>{message}</span>
	{#if onretry}
		<button type="button" class="ml-auto font-semibold underline" onclick={onretry}>Retry</button>
	{/if}
</div>
