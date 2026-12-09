<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { MediaType } from '#lib/api/types.ts';
	import { type DiscoverList, discoverLists, discoverQuery } from '#lib/discover.ts';
	import { formatDate } from '#lib/dates.ts';
	import { libraryActions } from '#lib/library.ts';

	const client = useQueryClient();
	const types: { type: MediaType; label: string }[] = [
		{ type: 'movie', label: 'Movies' },
		{ type: 'series', label: 'Series' },
		{ type: 'game', label: 'Games' }
	];
	const titles: Record<DiscoverList, string> = { upcoming: 'Upcoming', popular: 'Popular', trending: 'Trending' };

	let type = $state<MediaType>('movie');
	const lists = discoverLists.map((list) => ({ list, q: createQuery(() => discoverQuery(api, list, type)) }));
	const actions = libraryActions(client, api);
	const track = createMutation(() => ({ mutationFn: (id: number) => actions.track(id) }));
</script>

<h1 class="mb-4 text-2xl font-semibold">Discover</h1>

<div role="tablist" aria-label="Media type" class="mb-6 flex gap-1">
	{#each types as t (t.type)}
		<button
			role="tab"
			aria-selected={type === t.type}
			onclick={() => (type = t.type)}
			class="rounded px-3 py-1.5 text-sm text-zinc-300 hover:bg-zinc-800 aria-selected:bg-zinc-800 aria-selected:text-white"
		>
			{t.label}
		</button>
	{/each}
</div>

{#if track.error}
	<p role="alert" class="mb-4 text-sm text-red-400">Could not track: {track.error.message}</p>
{/if}

{#each lists as { list, q } (list)}
	<section class="mb-8" aria-labelledby="list-{list}">
		<h2 id="list-{list}" class="mb-3 text-lg font-semibold">{titles[list]}</h2>
		{#if q.error}
			<p role="alert" class="text-sm text-red-400">{q.error.message}</p>
		{:else if q.data?.length === 0}
			<p class="text-sm text-zinc-400">Nothing here yet; Discover lists refresh every 6 hours.</p>
		{:else if q.data}
			<ul class="flex gap-4 overflow-x-auto pb-2">
				{#each q.data as item (item.id)}
					<li class="flex w-36 shrink-0 flex-col gap-1">
						<a href="/items/{item.id}" class="group flex flex-col gap-1">
							<div class="aspect-[2/3] overflow-hidden rounded bg-zinc-800">
								{#if item.cover}
									<img src={item.cover} alt="" loading="lazy" class="h-full w-full object-cover group-hover:opacity-80" />
								{/if}
							</div>
							<span class="truncate text-sm group-hover:underline" title={item.name}>{item.name}</span>
						</a>
						<span class="text-xs text-zinc-400">{formatDate(item.primaryReleaseDate, item.primaryReleasePrecision)}</span>
						{#if item.tracked}
							<span class="text-xs text-emerald-400">Tracked</span>
						{:else}
							<button
								onclick={() => track.mutate(item.id)}
								class="rounded bg-zinc-800 px-2 py-1 text-xs text-zinc-200 hover:bg-zinc-700"
								aria-label="Track {item.name}"
							>
								Track
							</button>
						{/if}
					</li>
				{/each}
			</ul>
		{:else}
			<p class="text-sm text-zinc-400">Loading…</p>
		{/if}
	</section>
{/each}
