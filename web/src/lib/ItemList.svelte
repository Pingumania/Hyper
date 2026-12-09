<script lang="ts">
	import { createInfiniteQuery, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { createWindowVirtualizer } from '@tanstack/svelte-virtual';
	import { api } from '#lib/api/index.ts';
	import type { ItemSummary, Page } from '#lib/api/types.ts';
	import { collectionsQuery, libraryActions } from '#lib/library.ts';
	import { formatDate } from '#lib/dates.ts';

	let {
		queryKey,
		path,
		collectionId,
		empty
	}: {
		queryKey: readonly unknown[];
		/** List endpoint; ?offset= and ?limit= are appended. */
		path: string;
		/** Set on a Collection page to offer removing Items from it. */
		collectionId?: number;
		empty: string;
	} = $props();

	const rowHeight = 72;
	const pageSize = 100;

	const client = useQueryClient();
	const actions = libraryActions(client, api);

	const list = createInfiniteQuery(() => ({
		queryKey,
		queryFn: ({ pageParam }) => api.get<Page<ItemSummary>>(`${path}${path.includes('?') ? '&' : '?'}offset=${pageParam}&limit=${pageSize}`),
		initialPageParam: 0,
		getNextPageParam: (last: Page<ItemSummary>, all: Page<ItemSummary>[]) => {
			const loaded = all.reduce((n, p) => n + p.items.length, 0);
			return last.items.length > 0 && loaded < last.total ? loaded : undefined;
		}
	}));
	const collections = createQuery(() => collectionsQuery(api));

	const items = $derived(list.data?.pages.flatMap((p) => p.items) ?? []);
	const total = $derived(list.data?.pages.at(-1)?.total ?? 0);

	let listEl = $state<HTMLElement>();
	const virtualizer = createWindowVirtualizer<HTMLElement>({ count: 0, estimateSize: () => rowHeight, overscan: 10 });
	$effect(() => {
		$virtualizer.setOptions({ count: items.length, scrollMargin: listEl?.offsetTop ?? 0 });
	});
	$effect(() => {
		const last = $virtualizer.getVirtualItems().at(-1);
		if (last && last.index >= items.length - 1 - pageSize / 4 && list.hasNextPage && !list.isFetchingNextPage) list.fetchNextPage();
	});

	let failed = $state('');
	async function run(action: Promise<unknown>) {
		failed = '';
		try {
			await action;
		} catch (err) {
			failed = err instanceof Error ? err.message : String(err);
		}
	}

	function untrack(item: ItemSummary) {
		if (confirm(`Untrack ${item.name}? It is also removed from all your Collections.`)) run(actions.untrack(item.id));
	}

	function addTo(item: ItemSummary, event: Event) {
		const select = event.currentTarget as HTMLSelectElement;
		const cid = Number(select.value);
		select.value = '';
		if (cid) run(actions.addToCollection(cid, item.id));
	}
</script>

{#if failed}
	<p role="alert" class="mb-3 text-sm text-red-400">{failed}</p>
{/if}

{#if list.error}
	<p role="alert" class="text-red-400">Could not load the list: {list.error.message}</p>
{:else if list.isPending}
	<p class="text-zinc-400">Loading…</p>
{:else if items.length === 0}
	<p class="text-zinc-400">{empty}</p>
{:else}
	<p class="mb-2 text-sm text-zinc-400">{total} {total === 1 ? 'Item' : 'Items'}</p>
	<ul bind:this={listEl} class="relative" style:height="{$virtualizer.getTotalSize()}px">
		{#each $virtualizer.getVirtualItems() as row (items[row.index]?.id ?? row.key)}
			{@const item = items[row.index]}
			{#if item}
				<li
					class="absolute inset-x-0 flex items-center gap-3 border-b border-zinc-800 px-1"
					style:height="{rowHeight}px"
					style:transform="translateY({row.start - $virtualizer.options.scrollMargin}px)"
				>
					{#if item.cover}
						<img src={item.cover} alt="" loading="lazy" class="h-14 w-10 shrink-0 rounded bg-zinc-800 object-cover" />
					{:else}
						<div class="h-14 w-10 shrink-0 rounded bg-zinc-800"></div>
					{/if}
					<div class="min-w-0 flex-1">
						<a href="/items/{item.id}" class="block truncate font-medium text-white hover:underline">{item.name}</a>
						<span class="text-sm text-zinc-400">{formatDate(item.primaryReleaseDate, item.primaryReleasePrecision)} · {item.mediaType}</span>
						{#if item.removed}<span class="ml-1 rounded bg-red-900/60 px-1.5 text-xs text-red-200">Removed</span>{/if}
					</div>
					{#if collections.data?.items.length}
						<select
							aria-label="Add {item.name} to a Collection"
							onchange={(e) => addTo(item, e)}
							class="rounded border border-zinc-700 bg-zinc-900 px-2 py-1 text-sm"
						>
							<option value="">Add to Collection…</option>
							{#each collections.data.items as c (c.id)}
								{#if c.id !== collectionId}
									<option value={c.id}>{c.name}</option>
								{/if}
							{/each}
						</select>
					{/if}
					{#if collectionId}
						<button
							onclick={() => run(actions.removeFromCollection(collectionId, item.id))}
							class="rounded px-2 py-1 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white">Remove from Collection</button
						>
					{/if}
					<button onclick={() => untrack(item)} class="rounded px-2 py-1 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-red-400">Untrack</button>
				</li>
			{/if}
		{/each}
	</ul>
{/if}
