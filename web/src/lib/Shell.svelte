<script lang="ts">
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { ApiError, api, meQuery } from '#lib/api/index.ts';
	import Search from '#lib/Search.svelte';

	let { children }: { children: Snippet } = $props();

	const client = useQueryClient();
	const me = createQuery(() => meQuery);

	// Add a page to the navigation here.
	const nav = [
		{ href: '/', label: 'Home' },
		{ href: '/changes', label: 'Changes' },
		{ href: '/calendar', label: 'Calendar' },
		{ href: '/discover', label: 'Discover' },
		{ href: '/library', label: 'Library' },
		{ href: '/collections', label: 'Collections' },
		{ href: '/preferences', label: 'Preferences' },
		{ href: '/about', label: 'About' },
		{ href: '/admin', label: 'Admin', admin: true }
	];

	async function logout() {
		await api.send('POST', '/api/logout');
		client.clear();
		goto('/login');
	}
</script>

{#if me.data}
	<div class="flex min-h-screen flex-col">
		<header class="border-b border-zinc-800 bg-zinc-900">
			<nav class="mx-auto flex max-w-6xl items-center gap-1 px-4 py-2" aria-label="Main">
				<a href="/" class="mr-4 text-lg font-semibold text-white">Hyper</a>
				{#each nav.filter((i) => !i.admin || me.data.role === 'admin') as item (item.href)}
					<a
						href={item.href}
						aria-current={page.url.pathname === item.href ? 'page' : undefined}
						class="rounded px-3 py-1.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white aria-[current=page]:bg-zinc-800 aria-[current=page]:text-white"
					>
						{item.label}
					</a>
				{/each}
				<Search />
				<span class="ml-auto text-sm text-zinc-400">{me.data.username}</span>
				<button onclick={logout} class="rounded px-3 py-1.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white">Log out</button>
			</nav>
		</header>
		<main class="mx-auto w-full max-w-6xl flex-1 px-4 py-6">
			{@render children()}
		</main>
	</div>
{:else if me.error && !(me.error instanceof ApiError && me.error.status === 401)}
	<p role="alert" class="p-6 text-red-400">Hyper could not load your account: {me.error.message}</p>
{/if}
