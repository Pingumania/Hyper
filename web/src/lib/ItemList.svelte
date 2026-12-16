<script lang="ts">
	import { untrack as ignoreDeps } from 'svelte';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import { createWindowVirtualizer } from '@tanstack/svelte-virtual';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { ItemSummary, Page } from '#lib/api/types.ts';
	import { coverGap, coverLayout } from '#lib/covers.ts';
	import ItemCard from '#lib/ItemCard.svelte';
	import { todayIn } from '#lib/dates.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';

	let {
		queryKey,
		path,
		collectionId,
		empty
	}: {
		queryKey: readonly unknown[];
		/** List endpoint; ?offset= and ?limit= are appended. An endpoint answering an array is one page. */
		path: string;
		/** Set on a Collection page to offer removing Items from it. */
		collectionId?: number;
		empty: string;
	} = $props();

	const pageSize = 100;
	const gapY = 20;

	const me = createQuery(() => meQuery);
	const today = $derived(todayIn(me.data?.timeZone || undefined));

	const list = createInfiniteQuery(() => ({
		queryKey,
		queryFn: async ({ pageParam }) => {
			const res = await api.get<Page<ItemSummary> | ItemSummary[]>(`${path}${path.includes('?') ? '&' : '?'}offset=${pageParam}&limit=${pageSize}`);
			// Search answers one unpaged array.
			return Array.isArray(res) ? { items: res, total: res.length } : res;
		},
		initialPageParam: 0,
		getNextPageParam: (last: Page<ItemSummary>, all: Page<ItemSummary>[]) => {
			const loaded = all.reduce((n, p) => n + p.items.length, 0);
			return last.items.length > 0 && loaded < last.total ? loaded : undefined;
		}
	}));

	const items = $derived(list.data?.pages.flatMap((p) => p.items) ?? []);
	const total = $derived(list.data?.pages.at(-1)?.total ?? 0);

	let listEl = $state<HTMLElement>();
	let width = $state(0);
	const cols = $derived(coverLayout(width, total, { all: true }).cols);
	const cardWidth = $derived((width - coverGap * (cols - 1)) / cols);
	// An ItemCard has a 1 px border; the part under its cover is 40 px tall.
	const rowHeight = $derived((cardWidth - 2) * 1.5 + 40 + 2 + gapY);
	const rows = $derived(Math.ceil(items.length / cols));

	const virtualizer = createWindowVirtualizer<HTMLElement>({ count: 0, estimateSize: () => 300, overscan: 4 });
	$effect(() => {
		const size = rowHeight;
		const options = { count: rows, estimateSize: () => size, scrollMargin: listEl?.offsetTop ?? 0 };
		// Both calls update the $virtualizer store, so depending on it would rerun this effect forever.
		ignoreDeps(() => {
			$virtualizer.setOptions(options);
			$virtualizer.measure();
		});
	});
	$effect(() => {
		const last = $virtualizer.getVirtualItems().at(-1);
		if (last && (last.index + 1) * cols >= items.length - pageSize / 4 && list.hasNextPage && !list.isFetchingNextPage) list.fetchNextPage();
	});

	let failed = $state('');
</script>

{#if failed}
	<Alert class="mb-3">{failed}</Alert>
{/if}

{#if list.error}
	<Alert>Could not load the list: {list.error.message}</Alert>
{:else if list.isPending}
	<p class={ui.muted}>Loading…</p>
{:else if items.length === 0}
	<p class={ui.muted}>{empty}</p>
{:else}
	<p class="mb-4 {ui.muted}">{total} {total === 1 ? 'Item' : 'Items'}</p>
	<div bind:this={listEl} bind:clientWidth={width} class="relative" style:height="{$virtualizer.getTotalSize()}px">
		{#each $virtualizer.getVirtualItems() as row (row.key)}
			<ul
				class="absolute inset-x-0 grid"
				style:grid-template-columns="repeat({cols}, minmax(0, 1fr))"
				style:column-gap="{coverGap}px"
				style:transform="translateY({row.start - $virtualizer.options.scrollMargin}px)"
			>
				{#each items.slice(row.index * cols, row.index * cols + cols) as item (item.id)}
					<li class="min-w-0 transition-opacity {item.tracked ? '' : 'opacity-50 focus-within:opacity-100 hover:opacity-100'}">
						<ItemCard {item} {today} {collectionId} onfail={(message) => (failed = message)} />
					</li>
				{/each}
			</ul>
		{/each}
	</div>
{/if}
