<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { PEG_COLOURS } from '#lib/game/colours.ts';
	import Peg from './Peg.svelte';

	interface Props {
		colours: number;
		disabled?: boolean;
		onpick: (colour: number) => void;
	}

	let { colours, disabled = false, onpick }: Props = $props();

	const available = $derived(PEG_COLOURS.slice(0, colours));
</script>

<div class="flex flex-wrap justify-center gap-3" role="group" aria-label="Colours">
	{#each available as c (c.index)}
		<Peg
			colour={c.index}
			size="lg"
			{disabled}
			onclick={() => {
				onpick(c.index);
			}}
		/>
	{/each}
</div>
