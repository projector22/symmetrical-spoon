<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script lang="ts">
	import { resolve } from '$app/paths';
	import type { User } from '#lib/api/schemas.ts';
	import logo from '#lib/assets/logo.svg';

	interface Props {
		user: User;
		pathname: string;
		onlogout: () => void;
	}

	let { user, pathname, onlogout }: Props = $props();

	const links = [
		{ href: resolve('/'), label: 'Play', icon: '●' },
		{ href: resolve('/history'), label: 'History', icon: '☰' },
		{ href: resolve('/stats'), label: 'Stats', icon: '▲' },
		{ href: resolve('/leaderboard'), label: 'Leaders', icon: '★' }
	];

	function isActive(href: string): boolean {
		return href === '/'
			? pathname === '/' || pathname.startsWith('/play')
			: pathname.startsWith(href);
	}
</script>

<header
	class="sticky top-0 z-10 border-b border-slate-200 bg-white/90 backdrop-blur dark:border-slate-800 dark:bg-slate-900/90"
>
	<div class="mx-auto flex h-14 max-w-5xl items-center gap-4 px-4">
		<a href={resolve('/')} class="flex items-center gap-2 font-bold">
			<img src={logo} alt="" class="size-7" />
			<span>Mastermind</span>
		</a>
		<nav class="ml-6 hidden gap-1 md:flex" aria-label="Main">
			{#each links as link (link.href)}
				<a
					href={link.href}
					class={[
						'rounded-lg px-3 py-2 text-sm font-medium',
						isActive(link.href)
							? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300'
							: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'
					]}
					aria-current={isActive(link.href) ? 'page' : undefined}
				>
					{link.label}
				</a>
			{/each}
		</nav>
		<div class="ml-auto flex items-center gap-3 text-sm">
			<span class="text-slate-600 dark:text-slate-400">{user.username}</span>
			<button
				type="button"
				class="font-semibold text-indigo-600 dark:text-indigo-400"
				onclick={onlogout}
			>
				Sign out
			</button>
		</div>
	</div>
</header>

<!-- Bottom tab bar for small screens, within thumb reach. -->
<nav
	class="fixed inset-x-0 bottom-0 z-10 grid grid-cols-4 border-t border-slate-200 bg-white pb-[env(safe-area-inset-bottom)] md:hidden dark:border-slate-800 dark:bg-slate-900"
	aria-label="Main"
>
	{#each links as link (link.href)}
		<a
			href={link.href}
			class={[
				'flex flex-col items-center gap-0.5 py-2 text-xs font-medium',
				isActive(link.href) ? 'text-indigo-600 dark:text-indigo-400' : 'text-slate-500'
			]}
			aria-current={isActive(link.href) ? 'page' : undefined}
		>
			<span aria-hidden="true" class="text-base">{link.icon}</span>
			{link.label}
		</a>
	{/each}
</nav>
