<script lang="ts">
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import BrowseHeader from '#lib/BrowseHeader.svelte';
	import { type DiscoverList, discoverLists, discoverQuery } from '#lib/discover.ts';
	import { todayIn } from '#lib/dates.ts';
	import ItemCard from '#lib/ItemCard.svelte';
	import { liveSearch } from '#lib/liveSearch.svelte.ts';
	import { typeParam } from '#lib/search.ts';
	import { mediaPlural, ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import CoverGrid from '#lib/ui/CoverGrid.svelte';

	const me = createQuery(() => meQuery);
	const today = $derived(todayIn(me.data?.timeZone || undefined));

	const lists: Record<DiscoverList, string> = { upcoming: 'Upcoming', popular: 'Popular', trending: 'Trending' };
	const list = $derived(discoverLists.find((l) => l === page.url.searchParams.get('list')) ?? 'upcoming');
	/** '' lists movies but searches every Media type. */
	const picked = $derived(typeParam(page.url));
	const type = $derived(picked || 'movie');
	const listed = createQuery(() => discoverQuery(api, list, type));

	let q = $state('');
	const term = $derived(q.trim());
	const search = liveSearch(() => ({ q, scope: { scope: 'everywhere' }, type: picked }));

	const items = $derived(term ? search.results : listed.data);
	const error = $derived(term ? search.error : listed.error);
	const searching = $derived(term !== '' && search.searching);
	let failed = $state('');
</script>

<BrowseHeader title="Discover" bind:q placeholder="Search movies, series and games" {lists} {list} type={term ? picked : type} all={term !== ''} />

{#if failed}
	<Alert class="mb-4">{failed}</Alert>
{/if}
{#if error}
	<Alert class="mb-4">{error.message}</Alert>
{/if}

{#if items?.length}
	<p class="mb-4 {ui.muted}">{items.length} {items.length === 1 ? 'Item' : 'Items'}{searching ? ', searching providers…' : ''}</p>
	<CoverGrid {items} all>
		{#snippet children(item)}
			<ItemCard {item} {today} onfail={(message) => (failed = message)} />
		{/snippet}
	</CoverGrid>
{:else if searching}
	<p class={ui.muted}>Searching providers…</p>
{:else if items}
	<p class={ui.muted}>
		{term ? `No ${picked ? mediaPlural[picked].toLowerCase() : 'Items'} match “${term}”.` : 'Nothing here yet; Discover lists refresh every 6 hours.'}
	</p>
{:else if !error}
	<p class={ui.muted}>Loading…</p>
{/if}
