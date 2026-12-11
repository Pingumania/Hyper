<script lang="ts">
	import { page } from '$app/state';
	import AddTitle from '#lib/AddTitle.svelte';
	import ItemList from '#lib/ItemList.svelte';
	import { libraryKey } from '#lib/library.ts';
	import { searchPath } from '#lib/search.ts';
	import { ui } from '#lib/style.ts';
	import Icon from '#lib/ui/Icon.svelte';

	const list = $derived(page.url.searchParams.get('list') === 'released' ? 'released' : 'upcoming');
	const views = [
		{ list: 'upcoming', label: 'Upcoming' },
		{ list: 'released', label: 'Released' }
	];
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

{#if term}
	{#key term}
		<ItemList queryKey={['library', 'search', term]} path={searchPath(term, { scope: 'library' }, '', true)} empty="No Items in your Library match “{term}”." />
	{/key}
{:else}
	<nav class="mb-6 {ui.segmented}" aria-label="Library views">
		{#each views as v (v.list)}
			<a href="/library?list={v.list}" aria-current={list === v.list ? 'page' : undefined} class={ui.segment}>{v.label}</a>
		{/each}
	</nav>

	{#key list}
		<ItemList
			queryKey={libraryKey(list)}
			path="/api/library?list={list}"
			empty={list === 'upcoming' ? 'Nothing upcoming in your Library. Track an Item to see it here.' : 'No Released Items in your Library yet.'}
		/>
	{/key}
{/if}
