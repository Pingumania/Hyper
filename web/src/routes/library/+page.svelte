<script lang="ts">
	import { page } from '$app/state';
	import type { MediaType } from '#lib/api/types.ts';
	import AddTitle from '#lib/AddTitle.svelte';
	import ItemList from '#lib/ItemList.svelte';
	import { libraryKey } from '#lib/library.ts';
	import { searchPath } from '#lib/search.ts';
	import { mediaText, ui } from '#lib/style.ts';
	import Icon from '#lib/ui/Icon.svelte';

	const list = $derived(page.url.searchParams.get('list') === 'released' ? 'released' : 'upcoming');
	const views = [
		{ list: 'upcoming', label: 'Upcoming' },
		{ list: 'released', label: 'Released' }
	];
	const types: { type: MediaType | ''; label: string }[] = [
		{ type: '', label: 'All' },
		{ type: 'movie', label: 'Movies' },
		{ type: 'series', label: 'Series' },
		{ type: 'game', label: 'Games' }
	];
	const selected = $derived(types.find((t) => t.type === page.url.searchParams.get('type')) ?? types[0]);
	const type = $derived(selected.type);
	const things = $derived(type ? selected.label.toLowerCase() : 'Items');
	const empty = $derived.by(() => {
		if (list === 'upcoming') return type ? `No upcoming ${things} in your Library.` : 'Nothing upcoming in your Library. Track an Item to see it here.';
		return type === 'series' ? 'A series is never Released. Tracked series are under Upcoming.' : `No Released ${things} in your Library yet.`;
	});

	let q = $state('');
	const term = $derived(q.trim());
</script>

<header class="mb-5 flex flex-wrap items-center justify-between gap-4">
	<h1 class={ui.h1}>Library</h1>
	<div class="flex flex-1 flex-wrap items-center gap-3">
		<label class="flex h-11 min-w-56 flex-1 items-center gap-2.5 rounded-row border border-line bg-surface px-3.5 text-muted focus-within:border-action">
			<Icon name="search" size={18} />
			<input type="search" bind:value={q} aria-label="Search your Library" placeholder="Search your Library…" class="min-w-0 flex-1 bg-transparent text-sm text-ink outline-none placeholder:text-muted" />
		</label>
		<AddTitle />
	</div>
</header>

<div class="mb-6 flex flex-wrap gap-3">
	{#if !term}
		<nav class={ui.segmented} aria-label="Library views">
			{#each views as v (v.list)}
				<a href="/library?list={v.list}&type={type}" aria-current={list === v.list ? 'page' : undefined} class={ui.segment}>{v.label}</a>
			{/each}
		</nav>
	{/if}
	<nav class={ui.segmented} aria-label="Media type">
		{#each types as t (t.type)}
			<a href="/library?list={list}&type={t.type}" aria-current={type === t.type ? 'page' : undefined} class="{ui.segment} gap-2">
				{#if t.type}<span class={mediaText[t.type]}><Icon name={t.type} size={20} /></span>{/if}{t.label}
			</a>
		{/each}
	</nav>
</div>

{#if term}
	{#key term + type}
		<ItemList queryKey={['library', 'search', term, type]} path={searchPath(term, { scope: 'library' }, type, true)} empty="No {things} in your Library match “{term}”." />
	{/key}
{:else}
	{#key list + type}
		<ItemList
			queryKey={libraryKey(list, type)}
			path="/api/library?list={list}&type={type}"
			{empty}
		/>
	{/key}
{/if}
