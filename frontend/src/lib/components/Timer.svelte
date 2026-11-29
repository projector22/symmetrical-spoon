<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { formatDuration } from '#lib/format.ts';

	interface Props {
		/** Returns the elapsed play time in milliseconds at monotonic time `now`. */
		elapsed: (now: number) => number;
		running: boolean;
	}

	let { elapsed, running }: Props = $props();

	let now = $state(performance.now());

	$effect(() => {
		if (!running) return;
		const handle = setInterval(() => {
			now = performance.now();
		}, 250);
		return () => {
			clearInterval(handle);
		};
	});

	const text = $derived(formatDuration(elapsed(now)));
</script>

<span class="font-mono text-lg tabular-nums" role="timer" aria-label="Play time">{text}</span>
