<script lang="ts">
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { ApiError, api, meQuery } from '#lib/api/index.ts';
	import Search from '#lib/Search.svelte';
	import { scopeFor } from '#lib/search.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { IconName } from '#lib/ui/icons.ts';

	let { children }: { children: Snippet } = $props();

	const client = useQueryClient();
	const me = createQuery(() => meQuery);

	// Add a page to the navigation here.
	// Colour marks the kind of page: browsing, the user's own Items, or settings.
	const nav: { href: string; label: string; icon: IconName; color: string; admin?: boolean }[] = [
		{ href: '/', label: 'Home', color: 'text-action', icon: 'home' },
		{ href: '/calendar', label: 'Calendar', color: 'text-action', icon: 'calendar' },
		{ href: '/discover', label: 'Discover', color: 'text-action', icon: 'discover' },
		{ href: '/library', label: 'Library', color: 'text-tracked', icon: 'library' },
		{ href: '/collections', label: 'Collections', color: 'text-collection', icon: 'collection' },
		{ href: '/admin', label: 'Admin', color: 'text-muted', icon: 'preferences', admin: true },
		{ href: '/about', label: 'About', color: 'text-muted', icon: 'about' }
	];

	async function logout() {
		await api.send('POST', '/api/logout');
		client.clear();
		goto('/login');
	}
</script>

{#if me.data}
	<div class="flex min-h-screen flex-col md:flex-row">
		<nav
			class="flex shrink-0 flex-wrap items-center gap-2 border-b border-raised px-4 py-3 md:sticky md:top-0 md:h-screen md:w-20 md:flex-col md:flex-nowrap md:gap-2.5 md:overflow-x-hidden md:overflow-y-auto md:border-r md:border-b-0 md:py-5"
			aria-label="Main"
		>
			<a href="/" aria-label="Hyper" title="Hyper" class="flex size-10 shrink-0 items-center justify-center rounded-icon bg-action text-on-accent md:mb-4.5">
				<Icon name="hourglass" size={22} stroke={2.2} />
			</a>
			{#each nav.filter((i) => !i.admin || me.data.role === 'admin') as item (item.href)}
				<a
					href={item.href}
					aria-label={item.label}
					title={item.label}
					aria-current={page.url.pathname === item.href ? 'page' : undefined}
					class="relative flex size-10 shrink-0 items-center justify-center rounded-icon bg-current/12 md:size-12 hover:bg-current/20 aria-[current=page]:bg-current/30 {item.color}"
				>
					{#if page.url.pathname === item.href}<span class="absolute top-3 -left-4 hidden h-6 w-1 rounded-full bg-current md:block"></span>{/if}
					<Icon name={item.icon} size={22} />
				</a>
			{/each}
			<a
				href="/preferences"
				aria-label="Preferences for {me.data.username}"
				title="Preferences for {me.data.username}"
				aria-current={page.url.pathname === '/preferences' ? 'page' : undefined}
				class="relative ml-auto flex size-10 shrink-0 items-center justify-center rounded-icon bg-white/8 md:size-12 text-soft hover:bg-white/14 hover:text-ink md:mt-auto md:ml-0 aria-[current=page]:bg-action/30 aria-[current=page]:text-action"
			>
				{#if page.url.pathname === '/preferences'}<span class="absolute top-3 -left-4 hidden h-6 w-1 rounded-full bg-current md:block"></span>{/if}
				<Icon name="user" size={22} />
			</a>
			<button onclick={logout} aria-label="Log out" title="Log out" class="flex size-10 shrink-0 items-center justify-center rounded-icon text-muted md:size-12 hover:bg-raised hover:text-ink">
				<Icon name="logout" size={22} />
			</button>
		</nav>
		<div class="flex min-w-0 flex-1 flex-col">
			<!-- The Library page has its own Library search in its header. -->
			{#if page.url.pathname === '/discover' || scopeFor(page.url.pathname).scope === 'collection'}
				<header class="px-4 pt-6 md:px-9">
					<Search />
				</header>
			{/if}
			<main class="w-full flex-1 px-4 py-7 md:px-9">
				{@render children()}
			</main>
		</div>
	</div>
{:else if me.error && !(me.error instanceof ApiError && me.error.status === 401)}
	<div class="p-6"><Alert>Hyper could not load your account: {me.error.message}</Alert></div>
{/if}
