<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { MediaType } from '#lib/api/types.ts';
	import { type DiscoverList, discoverLists, discoverQuery } from '#lib/discover.ts';
	import { todayIn } from '#lib/dates.ts';
	import ItemCard from '#lib/ItemCard.svelte';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import CoverGrid from '#lib/ui/CoverGrid.svelte';

	const me = createQuery(() => meQuery);
	const today = $derived(todayIn(me.data?.timeZone || undefined));
	const types: { type: MediaType; label: string }[] = [
		{ type: 'movie', label: 'Movies' },
		{ type: 'series', label: 'Series' },
		{ type: 'game', label: 'Games' }
	];
	const titles: Record<DiscoverList, string> = { upcoming: 'Upcoming', popular: 'Popular', trending: 'Trending' };

	let type = $state<MediaType>('movie');
	const lists = discoverLists.map((list) => ({ list, q: createQuery(() => discoverQuery(api, list, type)) }));
	let failed = $state('');
</script>

<h1 class="mb-5 {ui.h1}">Discover</h1>

<div role="tablist" aria-label="Media type" class="mb-8 {ui.segmented}">
	{#each types as t (t.type)}
		<button role="tab" aria-selected={type === t.type} onclick={() => (type = t.type)} class={ui.segment}>
			{t.label}
		</button>
	{/each}
</div>

{#if failed}
	<Alert class="mb-4">{failed}</Alert>
{/if}

{#each lists as { list, q } (list)}
	<section class="mb-10" aria-labelledby="list-{list}">
		<h2 id="list-{list}" class="mb-4 {ui.h2}">{titles[list]}</h2>
		{#if q.error}
			<Alert>{q.error.message}</Alert>
		{:else if q.data?.length === 0}
			<p class={ui.muted}>Nothing here yet; Discover lists refresh every 6 hours.</p>
		{:else if q.data}
			<CoverGrid items={q.data}>
				{#snippet children(item)}
					<ItemCard {item} {today} onfail={(message) => (failed = message)} />
				{/snippet}
			</CoverGrid>
		{:else}
			<p class={ui.muted}>Loading…</p>
		{/if}
	</section>
{/each}
