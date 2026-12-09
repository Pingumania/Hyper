<script lang="ts">
	import { page } from '$app/state';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Relation, Release } from '#lib/api/types.ts';
	import { collectionsKey, collectionsQuery, libraryActions } from '#lib/library.ts';
	import BlurImage from '#lib/BlurImage.svelte';
	import { formatDate, todayIn } from '#lib/dates.ts';
	import { episodeCode, headerStatus, isWebUrl, itemHref, itemQuery, releaseName, seasons } from '#lib/item.ts';

	const client = useQueryClient();
	const id = $derived(Number(page.params.id));
	const me = createQuery(() => meQuery);
	const q = createQuery(() => itemQuery(api, id));
	const collections = createQuery(() => collectionsQuery(api));

	const item = $derived(q.data);
	const d = $derived(item?.details);
	const today = $derived(todayIn(me.data?.timeZone || undefined));
	const status = $derived(item ? headerStatus(item, today) : '');
	const backdrop = $derived(d?.artwork?.[0]);
	const typeLabel = { movie: 'Movie', series: 'Series', game: 'Game' };
	const relationLabel: Record<Relation, string> = {
		franchise: 'Franchise',
		sequel: 'Sequels',
		prequel: 'Prequels',
		dlc: 'DLCs',
		expansion: 'Expansions',
		remake: 'Remakes',
		remaster: 'Remasters',
		port: 'Ports',
		similar: 'Similar'
	};
	const related = $derived(
		Object.entries(Object.groupBy(item?.related ?? [], (r) => r.relation)) as [Relation, NonNullable<typeof item>['related']][]
	);

	const refresh = () => {
		client.invalidateQueries({ queryKey: ['item', id] });
		client.invalidateQueries({ queryKey: ['library'] });
	};
	const actions = libraryActions(client, api);
	const track = createMutation(() => ({
		mutationFn: (on: boolean) => (on ? actions.track(id) : actions.untrack(id)),
		onSuccess: refresh
	}));
	const toggleTracked = (name: string, tracked: boolean) => {
		if (!tracked || confirm(`Untrack ${name}? It is also removed from all your Collections.`)) track.mutate(!tracked);
	};
	const removeFrom = createMutation(() => ({
		mutationFn: (cid: number) => actions.removeFromCollection(cid, id),
		onSuccess: refresh
	}));
	const inCollections = $derived(collections.data?.items.filter((c) => item?.collections.includes(c.id)) ?? []);
	const addTo = createMutation(() => ({
		mutationFn: (cid: number) => actions.addToCollection(cid, id),
		onSuccess: () => {
			refresh();
			client.invalidateQueries({ queryKey: collectionsKey });
		}
	}));

	const duration = (seconds: number) => `${Math.round(seconds / 3600)} h`;
	const runtime = (minutes: number) => (minutes >= 60 ? `${Math.floor(minutes / 60)} h ${minutes % 60} min` : `${minutes} min`);
	const multiplayer = (m: NonNullable<NonNullable<typeof d>['multiplayer']>[number]) =>
		[
			m.platform,
			m.onlineMax && `online up to ${m.onlineMax}`,
			m.offlineMax && `offline up to ${m.offlineMax}`,
			(m.onlineCoop || m.onlineCoopMax) && `online co-op${m.onlineCoopMax ? ` up to ${m.onlineCoopMax}` : ''}`,
			(m.offlineCoop || m.offlineCoopMax) && `offline co-op${m.offlineCoopMax ? ` up to ${m.offlineCoopMax}` : ''}`,
			m.lanCoop && 'LAN co-op',
			m.splitscreen && 'split screen',
			m.dropIn && 'drop-in'
		]
			.filter(Boolean)
			.join(', ');
	const unixDate = (s: number) => new Date(s * 1000).toLocaleString();
	const prefetch = (rid: number) => client.prefetchQuery(itemQuery(api, rid));
</script>

{#snippet list(label: string, values?: string[])}
	{#if values?.length}
		<dt class="text-zinc-400">{label}</dt>
		<dd>{values.join(', ')}</dd>
	{/if}
{/snippet}

{#snippet history(r: Release)}
	{#if r.history.length}
		<details class="text-xs text-zinc-400">
			<summary class="cursor-pointer">{r.history.length === 1 ? '1 Date change' : `${r.history.length} Date changes`}</summary>
			<ul class="mt-1 space-y-0.5">
				{#each r.history as c (c.changedAt)}
					<li>
						{formatDate(c.oldDate, c.oldPrecision)} → {c.newPrecision ? formatDate(c.newDate, c.newPrecision) : 'no date'}
						<span class="text-zinc-500">({unixDate(c.changedAt)})</span>
					</li>
				{/each}
			</ul>
		</details>
	{/if}
{/snippet}

{#snippet releaseTable(rows: Release[], name: (r: Release) => string)}
	<table class="w-full text-sm">
		<tbody>
			{#each rows as r, i (i)}
				<tr class="border-b border-zinc-800 align-top">
					<td class="py-1.5 pr-4">{name(r)}</td>
					<td class="py-1.5 pr-4 whitespace-nowrap">
						{formatDate(r.localDay || r.date, r.precision)}
						{#if r.precision !== 'day' && r.precision !== 'tba'}<span class="text-xs text-zinc-500">({r.precision})</span>{/if}
					</td>
					<td class="py-1.5">{@render history(r)}</td>
				</tr>
			{/each}
		</tbody>
	</table>
{/snippet}

{#if q.error}
	<p role="alert" class="text-red-400">Hyper could not load this Item: {q.error.message}</p>
{:else if item}
	<header class="relative -mx-4 -mt-6 mb-6 overflow-hidden">
		{#if backdrop}
			<BlurImage src={backdrop.url} blurhash={backdrop.blurhash} class="absolute inset-0 h-full w-full opacity-30" />
		{/if}
		<div class="relative flex flex-col gap-6 bg-gradient-to-t from-zinc-950 to-zinc-950/40 px-4 py-8 sm:flex-row">
			{#if item.cover}
				<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="aspect-[2/3] w-40 shrink-0 rounded shadow-lg" />
			{/if}
			<div class="flex flex-col gap-2">
				<p class="text-sm text-zinc-400">
					{typeLabel[item.mediaType]}{#if item.primaryReleaseDate} · {item.primaryReleaseDate.slice(0, 4)}{/if}
				</p>
				<h1 class="text-3xl font-semibold text-white">{item.name}</h1>
				{#if item.originalName}<p class="text-zinc-400">{item.originalName}</p>{/if}
				{#if item.tagline}<p class="text-zinc-300 italic">{item.tagline}</p>{/if}
				<p class="text-lg">
					{formatDate(item.primaryReleaseDate, item.primaryReleasePrecision)}
					{#if status}<span class="ml-2 rounded bg-zinc-800 px-2 py-0.5 text-sm">{status}</span>{/if}
				</p>
				<div class="mt-2 flex flex-wrap items-center gap-2 text-sm">
					<button
						onclick={() => toggleTracked(item.name, item.tracked)}
						disabled={track.isPending}
						class="rounded px-3 py-1.5 {item.tracked ? 'bg-zinc-800 hover:bg-zinc-700' : 'bg-emerald-600 text-white hover:bg-emerald-500'}"
					>
						{item.tracked ? 'Untrack' : 'Track'}
					</button>
					{#if collections.data?.items.length}
						<select
							aria-label="Add to Collection"
							class="rounded bg-zinc-800 px-3 py-1.5"
							onchange={(e) => {
								const s = e.currentTarget;
								if (s.value) addTo.mutate(Number(s.value));
								s.value = '';
							}}
						>
							<option value="">Add to Collection…</option>
							{#each collections.data.items.filter((c) => !item.collections.includes(c.id)) as c (c.id)}
								<option value={c.id}>{c.name}</option>
							{/each}
						</select>
					{/if}
					<a href="/api/items/{item.id}/calendar.ics" download class="rounded bg-zinc-800 px-3 py-1.5 hover:bg-zinc-700">Add to calendar</a>
					{#if addTo.isSuccess}<span role="status" class="text-emerald-400">Added.</span>{/if}
					{#if track.error || addTo.error || removeFrom.error}<span role="alert" class="text-red-400"
							>{(track.error ?? addTo.error ?? removeFrom.error)?.message}</span
						>{/if}
				</div>
				{#if inCollections.length}
					<ul class="flex flex-wrap gap-2 text-sm" aria-label="Collections">
						{#each inCollections as c (c.id)}
							<li class="flex items-center gap-1 rounded bg-zinc-800 py-0.5 pr-1 pl-2">
								<a href="/collections/{c.id}" class="hover:underline">{c.name}</a>
								<button onclick={() => removeFrom.mutate(c.id)} aria-label="Remove from {c.name}" class="rounded px-1 text-zinc-400 hover:text-red-400"
									>×</button
								>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		</div>
	</header>

	{#if item.removedAt}
		<p role="alert" class="mb-6 rounded border border-amber-700 bg-amber-950 px-4 py-2 text-amber-200">
			Removed at provider since {unixDate(item.removedAt)}. Its data is no longer updated.
		</p>
	{/if}

	<div class="grid gap-8 lg:grid-cols-[1fr_18rem]">
		<div class="flex min-w-0 flex-col gap-8">
			{#if item.releases.length}
				<section>
					<h2 class="mb-2 text-xl font-semibold">Release</h2>
					{#if item.mediaType === 'series'}
						{#each seasons(item.releases) as s (s.name)}
							<details open={s.episodes[0].season === item.nextEpisode?.season} class="mb-2">
								<summary class="cursor-pointer font-medium">{s.name} <span class="text-sm text-zinc-400">({s.episodes.length} episodes)</span></summary>
								{@render releaseTable(s.episodes, episodeCode)}
							</details>
						{/each}
					{:else}
						{@render releaseTable(item.releases, releaseName)}
					{/if}
				</section>
			{/if}

			{#if item.summary || item.genres?.length || item.keywords?.length || d?.themes?.length || d?.runtime || d?.timeToBeat || d?.ageRatings?.length || d?.gameModes?.length || d?.perspectives?.length || d?.multiplayer?.length || d?.languages?.length || d?.engines?.length}
				<section>
					<h2 class="mb-2 text-xl font-semibold">About</h2>
					{#if item.summary}<p class="mb-4 leading-relaxed whitespace-pre-line text-zinc-300">{item.summary}</p>{/if}
					<dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
						{@render list('Genres', item.genres)}
						{@render list('Themes', d?.themes)}
						{@render list('Keywords', item.keywords)}
						{#if d?.runtime}
							<dt class="text-zinc-400">{item.mediaType === 'series' ? 'Episode length' : 'Runtime'}</dt>
							<dd>{runtime(d.runtime)}</dd>
						{/if}
						{#if d?.timeToBeat}
							<dt class="text-zinc-400">Time to beat</dt>
							<dd>
								{[
									d.timeToBeat.hastily && `hastily ${duration(d.timeToBeat.hastily)}`,
									d.timeToBeat.normally && `normally ${duration(d.timeToBeat.normally)}`,
									d.timeToBeat.completely && `completely ${duration(d.timeToBeat.completely)}`
								]
									.filter(Boolean)
									.join(', ')}
							</dd>
						{/if}
						{@render list('Age ratings', d?.ageRatings?.map((a) => `${a.system} ${a.rating}`))}
						{@render list('Game modes', d?.gameModes)}
						{@render list('Perspectives', d?.perspectives)}
						{#if d?.multiplayer?.length}
							<dt class="text-zinc-400">Multiplayer</dt>
							<dd>{#each d.multiplayer as m, i (i)}<div>{multiplayer(m)}</div>{/each}</dd>
						{/if}
						{@render list('Languages', d?.languages)}
						{@render list('Engine', d?.engines)}
					</dl>
				</section>
			{/if}

			{#if d?.cast?.length || d?.crew?.length || d?.creators?.length || d?.developers?.length || d?.publishers?.length || d?.studios?.length || d?.networks?.length}
				<section>
					<h2 class="mb-2 text-xl font-semibold">People and companies</h2>
					<dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
						{@render list('Creators', d.creators)}
						{@render list('Cast', d.cast?.map((c) => (c.role ? `${c.name} (${c.role})` : c.name)))}
						{@render list('Crew', d.crew?.map((c) => (c.role ? `${c.name} (${c.role})` : c.name)))}
						{@render list('Developers', d.developers)}
						{@render list('Publishers', d.publishers)}
						{@render list('Studios', d.studios)}
						{@render list('Networks', d.networks)}
					</dl>
				</section>
			{/if}

			{#if d?.videos?.length || d?.screenshots?.length || (d?.artwork?.length ?? 0) > 1}
				<section>
					<h2 class="mb-2 text-xl font-semibold">Media</h2>
					<div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
						{#each d?.videos?.filter((v) => isWebUrl(v.url)) ?? [] as v (v.url)}
							<a href={v.url} target="_blank" rel="noopener noreferrer" class="flex flex-col gap-1 text-sm hover:text-white">
								{#if v.thumbnail}<BlurImage src={v.thumbnail.url} blurhash={v.thumbnail.blurhash} alt="" class="aspect-video rounded" />{/if}
								<span>{v.name}{#if v.type}<span class="text-zinc-500"> · {v.type}</span>{/if}</span>
							</a>
						{/each}
						{#each [...(d?.screenshots ?? []), ...(d?.artwork?.slice(1) ?? [])] as img (img.url)}
							<a href={img.url} target="_blank" rel="noopener noreferrer">
								<BlurImage src={img.url} blurhash={img.blurhash} alt="" class="aspect-video rounded" />
							</a>
						{/each}
					</div>
				</section>
			{/if}

			{#if related.length}
				<section>
					<h2 class="mb-2 text-xl font-semibold">Related</h2>
					{#each related as [relation, items] (relation)}
						<h3 class="mt-3 mb-2 text-sm text-zinc-400">{relationLabel[relation]}</h3>
						<ul class="grid grid-cols-3 gap-3 sm:grid-cols-5">
							{#each items ?? [] as r (r.id)}
								<li>
									<a href={itemHref(r.id)} onmouseenter={() => prefetch(r.id)} onfocus={() => prefetch(r.id)} class="flex flex-col gap-1 text-sm hover:text-white">
										{#if r.cover}
											<BlurImage src={r.cover} blurhash={r.coverBlurhash} alt="" class="aspect-[2/3] rounded" />
										{:else}
											<div class="aspect-[2/3] rounded bg-zinc-800"></div>
										{/if}
										<span>{r.name}</span>
										<span class="text-xs text-zinc-500">{formatDate(r.primaryReleaseDate, r.primaryReleasePrecision)}</span>
									</a>
								</li>
							{/each}
						</ul>
					{/each}
				</section>
			{/if}
		</div>

		<aside class="flex flex-col gap-6 text-sm">
			{#if d?.ratings?.length}
				<section>
					<h2 class="mb-2 font-semibold">Ratings</h2>
					<ul>
						{#each d.ratings as r (r.source)}
							<li>{r.source}: {Math.round(r.score)}/100{#if r.count}<span class="text-zinc-500"> ({r.count.toLocaleString()} votes)</span>{/if}</li>
						{/each}
					</ul>
				</section>
			{/if}
			{#if d?.links?.some((l) => isWebUrl(l.url))}
				<section>
					<h2 class="mb-2 font-semibold">Links</h2>
					<ul>
						{#each d.links.filter((l) => isWebUrl(l.url)) as l (l.url)}
							<li><a href={l.url} target="_blank" rel="noopener noreferrer" class="text-sky-400 hover:underline">{l.name}</a></li>
						{/each}
					</ul>
				</section>
			{/if}
			<p class="text-zinc-500">
				Source: {item.source.toUpperCase()}{#if item.refreshedAt}<br />Refreshed {unixDate(item.refreshedAt)}{/if}
			</p>
		</aside>
	</div>
{/if}
