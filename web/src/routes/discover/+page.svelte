<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { MediaType } from '#lib/api/types.ts';
	import { type DiscoverList, discoverLists, discoverQuery } from '#lib/discover.ts';
	import { todayIn } from '#lib/dates.ts';
	import { libraryActions } from '#lib/library.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import BlurImage from '#lib/BlurImage.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Countdown from '#lib/ui/Countdown.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';

	const client = useQueryClient();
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
	const actions = libraryActions(client, api);
	const track = createMutation(() => ({ mutationFn: (id: number) => actions.track(id) }));
</script>

<h1 class="mb-5 {ui.h1}">Discover</h1>

<div role="tablist" aria-label="Media type" class="mb-8 {ui.segmented}">
	{#each types as t (t.type)}
		<button role="tab" aria-selected={type === t.type} onclick={() => (type = t.type)} class={ui.segment}>
			{t.label}
		</button>
	{/each}
</div>

{#if track.error}
	<Alert class="mb-4">Could not track: {track.error.message}</Alert>
{/if}

{#each lists as { list, q } (list)}
	<section class="mb-10" aria-labelledby="list-{list}">
		<h2 id="list-{list}" class="mb-4 {ui.h2}">{titles[list]}</h2>
		{#if q.error}
			<Alert>{q.error.message}</Alert>
		{:else if q.data?.length === 0}
			<p class={ui.muted}>Nothing here yet; Discover lists refresh every 6 hours.</p>
		{:else if q.data}
			<ul class="flex gap-5 overflow-x-auto pb-2">
				{#each q.data as item (item.id)}
					<li class="flex w-[150px] shrink-0 flex-col gap-2.5">
						<div class="relative">
							<a href="/items/{item.id}" class="group flex flex-col gap-2.5">
								<span class="relative block aspect-[2/3] overflow-hidden rounded-cover bg-raised">
									{#if item.cover}<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="h-full w-full" />{/if}
									<span class="absolute top-2.5 left-2.5"><MediaBadge type={item.mediaType} /></span>
									<span class="absolute bottom-2.5 left-2.5">
										<Countdown date={item.primaryReleaseDate} precision={item.primaryReleasePrecision} {today} overlay />
									</span>
								</span>
								<span class="truncate text-sm font-medium group-hover:underline" title={item.name}>{item.name}</span>
							</a>
							<span class="absolute top-2.5 right-2.5">
								{#if item.tracked}
									<Badge name="check" label="Tracked" tone="bg-action text-on-accent" size={36} />
								{:else}
									<IconButton name="plus" label="Track {item.name}" size={36} tone="bg-on-accent/80 text-ink hover:bg-on-accent" onclick={() => track.mutate(item.id)} />
								{/if}
							</span>
						</div>
					</li>
				{/each}
			</ul>
		{:else}
			<p class={ui.muted}>Loading…</p>
		{/if}
	</section>
{/each}
