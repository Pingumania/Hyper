<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { ApiError, api, meQuery } from '#lib/api/index.ts';
	import Search from '#lib/Search.svelte';
	import { scopeFor } from '#lib/search.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { IconName } from '#lib/ui/icons.ts';

	let { children }: { children: Snippet } = $props();

	const me = createQuery(() => meQuery);

	// Kept in this browser. Phones show the top bar either way.
	const collapsedKey = 'hyper-sidebar-collapsed';
	let collapsed = $state(localStorage.getItem(collapsedKey) === 'true');
	function toggleSidebar() {
		collapsed = !collapsed;
		localStorage.setItem(collapsedKey, String(collapsed));
	}
	const row = 'md:h-12 md:w-full md:rounded-row motion-safe:transition-colors motion-safe:duration-200';
	// Icons have about 2 px of empty space inside their box; without it the drawn icon and name are centred, not the box.
	const inset = $derived(`motion-safe:transition-[margin] motion-safe:duration-200 ${collapsed ? '' : 'md:-ml-0.5'}`);

	// Add a page to the navigation here.
	// Colour marks the kind of page: browsing, the user's own Items, or settings.
	const nav: { href: string; label: string; icon: IconName; color: string; admin?: boolean }[] = [
		{ href: '/', label: 'Calendar', color: 'text-action', icon: 'calendar' },
		{ href: '/discover', label: 'Discover', color: 'text-action', icon: 'discover' },
		{ href: '/library', label: 'Library', color: 'text-tracked', icon: 'library' },
		{ href: '/collections', label: 'Collections', color: 'text-collection', icon: 'collection' },
		{ href: '/admin', label: 'Admin', color: 'text-muted', icon: 'preferences', admin: true },
		{ href: '/about', label: 'About', color: 'text-muted', icon: 'about' }
	];
</script>

<!-- The column shrinks from 1fr to 0fr because a width of auto cannot be animated. -->
{#snippet label(text: string, cls: string)}
	<span class="hidden md:grid motion-safe:transition-all motion-safe:duration-200 {collapsed ? 'grid-cols-[0fr] opacity-0' : 'ml-3 grid-cols-[1fr]'}">
		<span class="min-w-0 overflow-hidden whitespace-nowrap {cls}">{text}</span>
	</span>
{/snippet}

{#snippet link(href: string, name: string, text: string, color: string, icon: IconName, picture = '')}
	{@const current = page.url.pathname === href}
	<a
		{href}
		aria-label={name}
		title={name}
		aria-current={current ? 'page' : undefined}
		class="group relative flex size-10 shrink-0 items-center justify-center rounded-icon bg-current/12 hover:bg-current/20 aria-[current=page]:bg-current/30 {row} {collapsed
			? ''
			: 'md:bg-transparent md:hover:bg-current/12 md:aria-[current=page]:bg-current/18'} {color}"
	>
		{#if current}
			<span class="absolute top-3 -left-4 hidden h-6 w-1 rounded-full bg-current motion-safe:transition-opacity motion-safe:duration-200 md:block {collapsed ? '' : 'opacity-0'}"></span>
		{/if}
		{#if picture}
			<img
				src={picture}
				alt=""
				class="size-10 max-w-none shrink-0 rounded-icon group-hover:opacity-85 motion-safe:transition-all motion-safe:duration-200 {collapsed ? 'md:size-12' : 'md:size-7'}"
			/>
		{:else}
			<Icon name={icon} size={22} class={inset} />
		{/if}
		{@render label(text, `text-sm font-medium ${current ? 'text-ink' : 'text-soft'}`)}
	</a>
{/snippet}

{#if me.data}
	<div class="flex min-h-screen flex-col md:flex-row">
		<!-- A visible scrollbar takes width on one side and pushes the rows off centre; the sidebar still scrolls without it. -->
		<nav
			class="flex shrink-0 flex-wrap items-center gap-2 border-b border-raised px-4 py-3 md:sticky md:top-0 md:h-screen md:flex-col md:flex-nowrap md:items-stretch md:gap-2.5 md:overflow-x-hidden md:overflow-y-auto md:[scrollbar-width:none] md:border-b-0 md:bg-card md:py-5 motion-safe:transition-[width] motion-safe:duration-200 {collapsed
				? 'md:w-20'
				: 'md:w-55'}"
			aria-label="Main"
		>
			<a href="/" aria-label="Hyper" title="Hyper" class="flex shrink-0 items-center justify-center rounded-icon md:mb-4.5">
				<img src="/logo.svg" alt="" class="size-10 max-w-none shrink-0 md:size-12" />
				{@render label('Hyper', 'font-display text-xl font-semibold')}
			</a>
			{#each nav.filter((i) => !i.admin || me.data.role === 'admin') as item (item.href)}
				{@render link(item.href, item.label, item.label, item.color, item.icon)}
			{/each}
			<button
				type="button"
				onclick={toggleSidebar}
				aria-label="{collapsed ? 'Expand' : 'Collapse'} sidebar"
				title="{collapsed ? 'Expand' : 'Collapse'} sidebar"
				class="hidden shrink-0 items-center justify-center text-muted hover:bg-white/8 hover:text-ink md:mt-auto md:flex {row}"
			>
				<Icon name={collapsed ? 'expand' : 'collapse'} size={22} class={inset} />
				{@render label('Collapse', 'text-sm font-medium')}
			</button>
			<div class="ml-auto shrink-0 md:ml-0">
				{@render link('/profile', `Profile of ${me.data.username}`, 'Profile', page.url.pathname === '/profile' ? 'text-action' : 'text-soft', 'user', me.data.picture)}
			</div>
		</nav>
		<div class="flex min-w-0 flex-1 flex-col border-raised md:border-l">
			<!-- Discover and Library have their own search in their headers. -->
			{#if scopeFor(page.url.pathname).scope === 'collection'}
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
