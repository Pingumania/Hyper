<script lang="ts">
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { ApiError, api, meQuery } from '#lib/api/index.ts';
	import Search from '#lib/Search.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { IconName } from '#lib/ui/icons.ts';

	let { children }: { children: Snippet } = $props();

	const client = useQueryClient();
	const me = createQuery(() => meQuery);

	// Add a page to the navigation here.
	const nav: { href: string; label: string; icon: IconName; admin?: boolean }[] = [
		{ href: '/', label: 'Home', icon: 'home' },
		{ href: '/changes', label: 'Changes', icon: 'changes' },
		{ href: '/calendar', label: 'Calendar', icon: 'calendar' },
		{ href: '/discover', label: 'Discover', icon: 'discover' },
		{ href: '/library', label: 'Library', icon: 'library' },
		{ href: '/collections', label: 'Collections', icon: 'collection' },
		{ href: '/preferences', label: 'Preferences', icon: 'preferences' },
		{ href: '/about', label: 'About', icon: 'about' },
		{ href: '/admin', label: 'Admin', icon: 'admin', admin: true }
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
					class="flex size-10 shrink-0 items-center justify-center rounded-icon text-muted md:size-12 hover:bg-raised hover:text-ink aria-[current=page]:bg-action/15 aria-[current=page]:text-action"
				>
					<Icon name={item.icon} size={22} />
				</a>
			{/each}
			<span class="ml-auto md:mt-auto md:ml-0"><Badge name="user" label="Signed in as {me.data.username}" size={40} /></span>
			<button onclick={logout} aria-label="Log out" title="Log out" class="flex size-10 shrink-0 items-center justify-center rounded-icon text-muted md:size-12 hover:bg-raised hover:text-ink">
				<Icon name="logout" size={22} />
			</button>
		</nav>
		<div class="flex min-w-0 flex-1 flex-col">
			<!-- The Library page has its own Library search in its header. -->
			{#if page.url.pathname !== '/library'}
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
