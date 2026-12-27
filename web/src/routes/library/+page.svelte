<script lang="ts">
	import { page } from '$app/state';
	import BrowseHeader from '#lib/BrowseHeader.svelte';
	import ItemList from '#lib/ItemList.svelte';
	import { libraryKey } from '#lib/library.ts';
	import { searchPath, typeParam } from '#lib/search.ts';
	import { mediaPlural, ui } from '#lib/style.ts';
	import Icon from '#lib/ui/Icon.svelte';

	const lists = { upcoming: 'Upcoming', released: 'Released' };
	const list = $derived(page.url.searchParams.get('list') === 'released' ? 'released' : 'upcoming');
	const type = $derived(typeParam(page.url));
	const things = $derived(type ? mediaPlural[type].toLowerCase() : 'Items');
	const empty = $derived.by(() => {
		if (list === 'upcoming') return type ? `No upcoming ${things} in your Library.` : 'Nothing upcoming in your Library. Track an Item to see it here.';
		return type === 'series' ? 'A series is never Released. Tracked series are under Upcoming.' : `No Released ${things} in your Library yet.`;
	});

	let q = $state('');
	const term = $derived(q.trim());
</script>

<BrowseHeader title="Library" bind:q placeholder="Search your Library" {lists} {list} {type} all />

{#if term}
	{#key term + type}
		<ItemList queryKey={['library', 'search', term, type]} path={searchPath(term, { scope: 'library' }, type, true)} empty="No {things} in your Library match “{term}”." />
	{/key}
{:else}
	{#key list + type}
		<ItemList queryKey={libraryKey(list, type)} path="/api/library?list={list}&type={type}" {empty}>
			{#if list === 'upcoming'}
				<a href="/discover?type={type}" class="mt-4 {ui.quiet}"><Icon name="discover" size={20} />Open Discover</a>
			{/if}
		</ItemList>
	{/key}
{/if}
