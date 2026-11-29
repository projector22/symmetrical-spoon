<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	interface Props {
		label?: string;
	}

	let { label = 'Loading…' }: Props = $props();
</script>

<div class="flex justify-center py-12" role="status">
	<span
		class="size-8 animate-spin rounded-full border-4 border-indigo-200 border-t-indigo-600"
		aria-hidden="true"
	></span>
	<span class="sr-only">{label}</span>
</div>
