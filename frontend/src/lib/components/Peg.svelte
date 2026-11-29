<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { pegColour } from '#lib/game/colours.ts';

	interface Props {
		colour: number | null;
		size?: 'sm' | 'md' | 'lg';
		/** Set for selectable slots; exposed as aria-pressed. Omit for plain buttons. */
		selected?: boolean;
		disabled?: boolean;
		/** Overrides the accessible name. */
		label?: string;
		onclick?: () => void;
	}

	let { colour, size = 'md', selected, disabled = false, label, onclick }: Props = $props();

	const info = $derived(colour === null ? null : pegColour(colour));
	const name = $derived(label ?? (info ? `${info.name} (${info.label})` : 'Empty slot'));
	const sizeClass = $derived(
		{ sm: 'size-7 text-xs', md: 'size-10 text-sm', lg: 'size-12 text-base' }[size]
	);
	const classes = $derived([
		'inline-flex shrink-0 items-center justify-center rounded-full font-bold shadow-inner transition-transform',
		sizeClass,
		info
			? info.lightBackground
				? 'text-slate-900'
				: 'text-white'
			: 'border-2 border-dashed border-slate-300 dark:border-slate-600',
		selected === true &&
			'ring-4 ring-indigo-500 ring-offset-2 ring-offset-white dark:ring-offset-slate-900'
	]);
</script>

{#if onclick}
	<button
		type="button"
		class={[classes, 'cursor-pointer active:scale-95 disabled:cursor-not-allowed']}
		style:background-color={info?.css}
		aria-label={name}
		aria-pressed={selected}
		{disabled}
		{onclick}
	>
		{info?.label ?? ''}
	</button>
{:else}
	<span class={classes} style:background-color={info?.css} role="img" aria-label={name}>
		{info?.label ?? ''}
	</span>
{/if}
