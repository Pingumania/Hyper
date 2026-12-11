<script lang="ts">
	import { untrack as ignoreDeps } from 'svelte';
	import { createInfiniteQuery, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { createWindowVirtualizer } from '@tanstack/svelte-virtual';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { ItemSummary, Page } from '#lib/api/types.ts';
	import { collectionsQuery, libraryActions } from '#lib/library.ts';
	import { todayIn } from '#lib/dates.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import BlurImage from '#lib/BlurImage.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Countdown from '#lib/ui/Countdown.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';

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
	const minCard = 150;
	const gapX = 20;
	const gapY = 28;
	// Title line, actions row and their gaps under each cover, in px.
	const below = 74;

	const client = useQueryClient();
	const actions = libraryActions(client, api);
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
	const collections = createQuery(() => collectionsQuery(api));

	const items = $derived(list.data?.pages.flatMap((p) => p.items) ?? []);
	const total = $derived(list.data?.pages.at(-1)?.total ?? 0);

	let listEl = $state<HTMLElement>();
	let width = $state(0);
	const cols = $derived(Math.max(2, Math.floor((width + gapX) / (minCard + gapX))));
	const rowHeight = $derived(((width - gapX * (cols - 1)) / cols) * 1.5 + below + gapY);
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
				style:column-gap="{gapX}px"
				style:transform="translateY({row.start - $virtualizer.options.scrollMargin}px)"
			>
				{#each items.slice(row.index * cols, row.index * cols + cols) as item (item.id)}
					<li class="flex min-w-0 flex-col gap-2.5">
						<a href="/items/{item.id}" class="group flex flex-col gap-2.5">
							<span class="relative block aspect-[2/3] overflow-hidden rounded-cover bg-raised">
							{#if item.cover}
								<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="h-full w-full" />
							{/if}
							<span class="absolute top-2.5 left-2.5"><MediaBadge type={item.mediaType} /></span>
							{#if item.removed}<span class="absolute top-2.5 right-2.5"><Badge name="removed" label="Removed" tone="bg-on-accent/80 text-error" /></span>{/if}
							<span class="absolute bottom-2.5 left-2.5">
								<Countdown date={item.primaryReleaseDate} precision={item.primaryReleasePrecision} {today} overlay />
							</span>
							</span>
							<span class="block h-5 truncate text-sm font-medium text-ink group-hover:underline" title={item.name}>{item.name}</span>
						</a>
						<div class="flex h-9 items-center gap-1.5">
							{#if collections.data?.items.length}
								<select
									aria-label="Add {item.name} to a Collection"
									title="Add to Collection"
									onchange={(e) => addTo(item, e)}
									class="h-9 min-w-0 flex-1 rounded-full bg-raised px-3 text-xs text-soft"
								>
									<option value="">Add to Collection…</option>
									{#each collections.data.items as c (c.id)}
										{#if c.id !== collectionId}
											<option value={c.id}>{c.name}</option>
										{/if}
									{/each}
								</select>
							{:else}
								<span class="flex-1"></span>
							{/if}
							{#if collectionId}
								<IconButton name="close" label="Remove {item.name} from Collection" size={36} onclick={() => run(actions.removeFromCollection(collectionId, item.id))} />
							{/if}
							<IconButton name="trash" label="Untrack {item.name}" size={36} onclick={() => untrack(item)} />
						</div>
					</li>
				{/each}
			</ul>
		{/each}
	</div>
{/if}
