<script lang="ts">
	import { page } from '$app/state';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Relation, Release } from '#lib/api/types.ts';
	import ItemCard from '#lib/ItemCard.svelte';
	import TrackButton from '#lib/TrackButton.svelte';
	import CappedGrid from '#lib/ui/CappedGrid.svelte';
	import CoverGrid from '#lib/ui/CoverGrid.svelte';
	import BlurImage from '#lib/BlurImage.svelte';
	import { countdown, formatDate, todayIn } from '#lib/dates.ts';
	import { dateStatus, episodeCode, headerStatus, isWebUrl, itemQuery, regionAgeRatings, regionReleases, releaseName, seasons } from '#lib/item.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Countdown from '#lib/ui/Countdown.svelte';
	import CollectionPicker from '#lib/CollectionPicker.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import type { IconName } from '#lib/ui/icons.ts';

	const client = useQueryClient();
	const id = $derived(Number(page.params.id));
	const me = createQuery(() => meQuery);
	const q = createQuery(() => itemQuery(api, id));

	const item = $derived(q.data);
	const d = $derived(item?.details);
	// Games are rated by boards such as PEGI, not by Region.
	const ages = $derived(item?.mediaType === 'game' ? (d?.ageRatings ?? []) : regionAgeRatings(d?.ageRatings ?? [], me.data?.region));
	const today = $derived(todayIn(me.data?.timeZone || undefined));
	const status = $derived(item ? headerStatus(item, today) : '');
	const backdrop = $derived(d?.artwork?.[0]);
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
	// Movies and series show only their trailers; games also show screenshots and artwork.
	const media = $derived(
		item?.mediaType === 'game'
			? [...(d?.videos?.filter((v) => isWebUrl(v.url)) ?? []), ...(d?.screenshots ?? []), ...(d?.artwork?.slice(1) ?? [])]
			: (d?.videos?.filter((v) => isWebUrl(v.url) && v.type === 'Trailer') ?? [])
	);
	const related = $derived(
		Object.entries(Object.groupBy(item?.related ?? [], (r) => r.relation)) as [Relation, NonNullable<typeof item>['related']][]
	);

	const refresh = () => {
		client.invalidateQueries({ queryKey: ['item', id] });
		client.invalidateQueries({ queryKey: ['library'] });
	};
	let failed = $state('');
	const reload = createMutation(() => ({
		mutationFn: () => api.send('POST', `/api/items/${id}/refresh`),
		onMutate: () => (failed = ''),
		onSuccess: refresh,
		onError: (err) => (failed = err.message)
	}));
	let picking = $state(false);
	let pickerBox = $state<HTMLElement>();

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

	const releaseTypeLabel = { theatrical: 'Theatrical', digital: 'Digital', physical: 'Physical' };
	const crew = (jobs: string[]) => [...new Set(d?.crew?.filter((c) => c.role && jobs.includes(c.role)).map((c) => c.name))];
	const join = (v?: (string | false | 0 | undefined)[]) => v?.filter(Boolean).join(', ') ?? '';
	// Colour marks the kind of fact: people, companies, descriptive words or ratings.
	type Fact = [icon: IconName, label: string, value: string, color: string];
	const facts = $derived(
		(
			[
				['crew', 'Directed by', join(crew(['Director'])), 'text-action'],
				['edit', 'Written by', join(crew(['Screenplay', 'Writer', 'Story', 'Novel'])), 'text-action'],
				['music', 'Music', join(crew(['Original Music Composer'])), 'text-action'],
				['user', 'Creators', join(d?.creators), 'text-action'],
				['studio', 'Developers', join(d?.developers), 'text-delayed'],
				['globe', 'Publishers', join(d?.publishers), 'text-delayed'],
				['studio', 'Studios', join(d?.studios), 'text-delayed'],
				['series', 'Networks', join(d?.networks), 'text-delayed'],
				[
					'hourglass',
					'Time to beat',
					join([
						d?.timeToBeat?.hastily && `hastily ${duration(d.timeToBeat.hastily)}`,
						d?.timeToBeat?.normally && `normally ${duration(d.timeToBeat.normally)}`,
						d?.timeToBeat?.completely && `completely ${duration(d.timeToBeat.completely)}`
					]),
					'text-game'
				],
				['genre', 'Themes', join(d?.themes), 'text-game'],
				['search', 'Keywords', join(item?.keywords), 'text-game'],
				['game', 'Game modes', join(d?.gameModes), 'text-game'],
				['discover', 'Perspectives', join(d?.perspectives), 'text-game'],
				['cast', 'Multiplayer', d?.multiplayer?.map(multiplayer).join('; ') ?? '', 'text-game'],
				['language', 'Languages', join(d?.languages), 'text-game'],
				['preferences', 'Engine', join(d?.engines), 'text-game'],
				['star', 'Ratings', join(d?.ratings?.map((r) => `${r.source} ${Math.round(r.score)}/100${r.count ? ` (${r.count.toLocaleString()} votes)` : ''}`)), 'text-rating']
			] as Fact[]
		).filter(([, , v]) => v)
	);
</script>

{#snippet history(r: Release)}
	{#if r.history.length}
		<details class="mt-1 text-xs text-muted">
			<summary class="cursor-pointer">{r.history.length === 1 ? '1 Date change' : `${r.history.length} Date changes`}</summary>
			<ul class="mt-1 space-y-0.5">
				{#each r.history as c (c.changedAt)}
					<li>
						{formatDate(c.oldDate, c.oldPrecision)} → {formatDate(c.newDate, c.newPrecision)}
						<span>({unixDate(c.changedAt)})</span>
					</li>
				{/each}
			</ul>
		</details>
	{/if}
{/snippet}

{#snippet releaseRows(rows: Release[])}
	<ul class="flex flex-col gap-1.5">
		{#each rows as r, i (i)}
			{@const day = r.localDay || r.date}
			{@const tone = countdown(day, r.precision, today).tone}
			<li class="px-4 py-2.5 {ui.row}">
				<div class="flex min-h-8 items-center gap-3.5">
					{#if r.episode !== undefined}
						<span class="{ui.tag} bg-raised tabular-nums">{episodeCode(r)}</span>
						<span class="min-w-0 flex-1 truncate text-sm text-soft">{r.name ?? ''}</span>
					{:else if r.country}
						<span class="{ui.tag} w-[38px] justify-center bg-raised tracking-wide">{r.country}</span>
						{#if r.releaseType}
							<span class="text-soft"><Icon name={r.releaseType} label={releaseTypeLabel[r.releaseType]} /></span>
						{/if}
						<span class="flex-1"></span>
					{:else}
						<span class="min-w-0 flex-1 truncate text-sm text-soft">{releaseName(r)}</span>
					{/if}
					<span class="text-right text-[15px] font-medium tabular-nums {tone === 'soon' ? 'text-action' : tone === 'unknown' ? 'text-muted' : 'text-ink'}">
						{r.precision === 'tba' ? '—' : formatDate(day, r.precision)}
					</span>
					<StatusBadge status={dateStatus(r)} />
				</div>
				{@render history(r)}
			</li>
		{/each}
	</ul>
{/snippet}

{#snippet heading(icon: IconName, text: string)}
	<h2 class="mb-3 flex items-center gap-2.5 {ui.h2}"><span class="text-action"><Icon name={icon} /></span>{text}</h2>
{/snippet}

<svelte:window
	onpointerdown={(e) => picking && !pickerBox?.contains(e.target as Node) && (picking = false)}
	onkeydown={(e) => picking && e.key === 'Escape' && (picking = false)}
/>

{#if q.error}
	<Alert>Hyper could not load this Item: {q.error.message}</Alert>
{:else if item}
	<section class="relative flex min-h-[440px] items-end rounded-hero bg-raised">
		{#if backdrop}
			<div class="absolute inset-0 overflow-hidden rounded-hero"><BlurImage src={backdrop.url} blurhash={backdrop.blurhash} class="h-full w-full" /></div>
		{/if}
		<div class="absolute inset-0 rounded-hero bg-on-accent/60"></div>
		<div class="relative flex w-full flex-wrap items-end gap-7 p-6 md:p-8">
			{#if item.cover}
				<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="aspect-[2/3] w-[260px] shrink-0 rounded-cover" />
			{/if}
			<div class="flex min-w-0 flex-[1_1_380px] flex-col gap-3.5">
				<div class="flex items-center gap-4">
					<MediaBadge type={item.mediaType} size={48} />
					<h1 class="min-w-0 font-display text-4xl leading-none font-bold wrap-anywhere md:text-[56px]">{item.name}</h1>
				</div>
				{#if item.originalName}<p class="text-soft">{item.originalName}</p>{/if}
				{#if item.tagline}<p class="text-soft italic">{item.tagline}</p>{/if}
				<div class="flex flex-wrap items-center gap-2 text-sm text-soft">
					{#if item.mediaType === 'series'}<span>{formatDate(item.primaryReleaseDate, item.primaryReleasePrecision)}</span>{/if}
					{#if d?.runtime}{#if item.mediaType === 'series'}<span aria-hidden="true">·</span>{/if}<span>{runtime(d.runtime)}</span>{/if}
					{#each ages as a, i (i)}
						<span class="rounded-[6px] border border-white/25 px-2 py-0.5 text-xs" title="{a.system} age rating">{ages.length > 1 ? `${a.system} ${a.rating}` : a.rating}</span>
					{/each}
					{#each item.genres ?? [] as g (g)}
						<span class="rounded-tag bg-white/8 px-2.5 py-1">{g}</span>
					{/each}
				</div>
				{#if item.summary}<p class="max-w-[70ch] leading-relaxed whitespace-pre-line text-soft">{item.summary}</p>{/if}
				<div class="flex flex-wrap items-center gap-2.5">
					{#if item.mediaType === 'series' && item.nextEpisode?.localDay}
						<span class="text-sm text-soft">Next: {episodeCode(item.nextEpisode)}</span>
						<Countdown date={item.nextEpisode.localDay} precision={item.nextEpisode.precision} {today} hero />
					{:else if item.mediaType === 'series'}
						{#if status}<span class="inline-flex h-12 items-center rounded-row bg-white/8 px-4 text-sm font-medium">{status}</span>{/if}
					{:else}
						<Countdown date={item.primaryReleaseDate} precision={item.primaryReleasePrecision} {today} hero />
					{/if}
					<TrackButton {item} size={48} onfail={(message) => (failed = message)} />
					<div bind:this={pickerBox} class="relative">
						<button
							type="button"
							aria-label="Collections"
							title="Collections"
							aria-expanded={picking}
							onclick={() => (picking = !picking)}
							class="inline-flex size-12 items-center justify-center rounded-icon border border-black text-collection transition-[color,background-color,scale] hover:bg-button-tint motion-safe:active:scale-86 {picking ? 'bg-button-tint' : 'bg-button'}"
						>
							<Icon name="collectionAdd" size={34} stroke={1.8} />
						</button>
						{#if picking}<CollectionPicker id={item.id} name={item.name} onfail={(message) => (failed = message)} onclose={() => (picking = false)} class="absolute top-full left-0 z-30 mt-2 w-64" />{/if}
					</div>
				</div>
				{#if failed}<span role="alert" class="inline-flex items-center gap-1.5 text-sm text-error"
						><Icon name="error" size={16} />{failed}</span
					>{/if}
			</div>
		</div>
	</section>

	{#if item.removedAt}
		<p role="alert" class="mt-6 flex items-center gap-3 rounded-row bg-error/15 px-4 py-3 text-sm text-error">
			<Icon name="removed" />Removed at provider since {unixDate(item.removedAt)}. Its data is no longer updated.
		</p>
	{/if}

	<div class="mt-8 flex flex-wrap items-start gap-8">
		<div class="flex min-w-0 flex-[999_1_520px] flex-col gap-8">

			{#if item.releases.length}
				<section>
					{@render heading('calendar', 'Release')}
					{#if item.mediaType === 'series'}
						{#each seasons(item.releases) as s (s.name)}
							<details open={s.episodes[0].season === item.nextEpisode?.season} class="mb-3">
								<summary class="mb-2 cursor-pointer font-display font-semibold"
									>{s.name} <span class="font-sans text-sm font-normal text-muted">({s.episodes.length} episodes)</span></summary
								>
								{@render releaseRows(s.episodes)}
							</details>
						{/each}
					{:else}
						{@render releaseRows(item.mediaType === 'movie' ? regionReleases(item.releases, me.data?.region) : item.releases)}
					{/if}
				</section>
			{/if}

			{#if media.length}
				<section>
					{@render heading('play', 'Media')}
					<CappedGrid items={media} min={200} gap={12} label="media">
						{#snippet children(m)}
							{#if 'name' in m}
								<a href={m.url} target="_blank" rel="noopener noreferrer" class="flex flex-col gap-1.5 text-sm">
									<span class="relative flex aspect-video items-center justify-center overflow-hidden rounded-cover bg-raised">
										{#if m.thumbnail}<span class="absolute inset-0"><BlurImage src={m.thumbnail.url} blurhash={m.thumbnail.blurhash} alt="" class="h-full w-full" /></span>{/if}
										<span class="relative flex size-12 items-center justify-center rounded-icon bg-on-accent/90"><Icon name="play" size={34} /></span>
									</span>
									<span>{m.name}{#if m.type}<span class="text-muted"> · {m.type}</span>{/if}</span>
								</a>
							{:else}
								<a href={m.url} target="_blank" rel="noopener noreferrer" aria-label="Open image" title="Open image">
									<BlurImage src={m.url} blurhash={m.blurhash} alt="" class="aspect-video rounded-cover" />
								</a>
							{/if}
						{/snippet}
					</CappedGrid>
				</section>
			{/if}

			{#if d?.cast?.length}
				<section>
					{@render heading('cast', 'Cast')}
					<CappedGrid items={d.cast} min={120} gap={12} label="cast">
						{#snippet children(c)}
							<div class="flex flex-col gap-1.5 text-center">
								{#if c.image}
									<BlurImage src={c.image.url} blurhash={c.image.blurhash} alt="" class="mb-0.5 aspect-[3/4] rounded-control" />
								{:else}
									<span class="mb-0.5 flex aspect-[3/4] items-center justify-center rounded-control bg-raised text-muted"><Icon name="user" size={32} /></span>
								{/if}
								<span class="text-[13px] leading-snug font-medium">{c.name}</span>
								{#if c.role}<span class="text-xs text-muted">{c.role}</span>{/if}
							</div>
						{/snippet}
					</CappedGrid>
				</section>
			{/if}

			{#if related.length}
				<section>
					{@render heading('library', 'Related')}
					{#each related as [relation, items] (relation)}
						<h3 class="mt-4 mb-3 text-sm text-muted">{relationLabel[relation]}</h3>
						<CoverGrid items={items ?? []} rows={2} label={relationLabel[relation].toLowerCase()}>
							{#snippet children(r)}
								<ItemCard item={r} {today} onfail={(message) => (failed = message)} prefetch={() => prefetch(r.id)} />
							{/snippet}
						</CoverGrid>
					{/each}
				</section>
			{/if}
		</div>

		<aside aria-label="Facts" class="flex min-w-0 flex-[1_1_340px] flex-col gap-1.5 {ui.panel}">
			{#if facts.length}
				<dl class="flex flex-col gap-1">
					{#each facts as [icon, label, value, color] (label)}
						<div class="flex min-h-11 items-center gap-3">
							<dt title={label} class="flex size-9 shrink-0 items-center justify-center rounded-icon bg-current/16 {color}">
								<span class="sr-only">{label}</span><Icon name={icon} size={26} />
							</dt>
							<dd class="text-sm">{value}</dd>
						</div>
					{/each}
				</dl>
			{/if}
			{#if d?.links?.some((l) => isWebUrl(l.url))}
				<div class="mt-2.5 flex flex-wrap gap-2 border-t border-line pt-3.5">
					{#each d.links.filter((l) => isWebUrl(l.url)) as l (l.url)}
						<a href={l.url} target="_blank" rel="noopener noreferrer" class="flex min-h-10 items-center gap-1.5 rounded-control bg-raised px-3.5 text-[13px] text-soft hover:text-ink">
							{l.name}<Icon name="external" size={13} />
						</a>
					{/each}
				</div>
			{/if}
			<p class="mt-2.5 text-xs text-muted">
				Source: {item.source.toUpperCase()}{#if item.refreshedAt}<br />Refreshed {unixDate(item.refreshedAt)}{/if}
			</p>
			{#if me.data?.role === 'admin'}
				<button type="button" disabled={reload.isPending} onclick={() => reload.mutate()} class="{ui.quiet} mt-2.5">
					{reload.isPending ? 'Refreshing…' : `Refresh from ${item.source.toUpperCase()}`}
				</button>
			{/if}
		</aside>
	</div>
{/if}
