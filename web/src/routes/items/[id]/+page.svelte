<script lang="ts">
	import { page } from '$app/state';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Relation, Release } from '#lib/api/types.ts';
	import { collectionsKey, collectionsQuery, libraryActions } from '#lib/library.ts';
	import BlurImage from '#lib/BlurImage.svelte';
	import { countdown, formatDate, todayIn } from '#lib/dates.ts';
	import { dateStatus, episodeCode, headerStatus, isWebUrl, itemHref, itemQuery, releaseName, seasons } from '#lib/item.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Countdown from '#lib/ui/Countdown.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import type { IconName } from '#lib/ui/icons.ts';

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

	const releaseTypeLabel = { theatrical: 'Theatrical', digital: 'Digital', physical: 'Physical' };
	const people = (ps?: { name: string; role?: string }[]) => ps?.map((c) => (c.role ? `${c.name} (${c.role})` : c.name));
	const join = (v?: (string | false | 0 | undefined)[]) => v?.filter(Boolean).join(', ') ?? '';
	type Fact = [icon: IconName, label: string, value: string];
	const facts = $derived(
		(
			[
				['crew', 'Crew', join(people(d?.crew))],
				['user', 'Creators', join(d?.creators)],
				['studio', 'Developers', join(d?.developers)],
				['studio', 'Publishers', join(d?.publishers)],
				['studio', 'Studios', join(d?.studios)],
				['studio', 'Networks', join(d?.networks)],
				['clock', item?.mediaType === 'series' ? 'Episode length' : 'Runtime', d?.runtime ? runtime(d.runtime) : ''],
				[
					'hourglass',
					'Time to beat',
					join([
						d?.timeToBeat?.hastily && `hastily ${duration(d.timeToBeat.hastily)}`,
						d?.timeToBeat?.normally && `normally ${duration(d.timeToBeat.normally)}`,
						d?.timeToBeat?.completely && `completely ${duration(d.timeToBeat.completely)}`
					])
				],
				['rating', 'Age ratings', join(d?.ageRatings?.map((a) => `${a.system} ${a.rating}`))],
				['genre', 'Genres', join(item?.genres)],
				['genre', 'Themes', join(d?.themes)],
				['genre', 'Keywords', join(item?.keywords)],
				['game', 'Game modes', join(d?.gameModes)],
				['discover', 'Perspectives', join(d?.perspectives)],
				['cast', 'Multiplayer', d?.multiplayer?.map(multiplayer).join('; ') ?? ''],
				['language', 'Languages', join(d?.languages)],
				['studio', 'Engine', join(d?.engines)],
				...(d?.ratings ?? []).map((r): Fact => ['star', `${r.source} rating`, `${Math.round(r.score)}/100${r.count ? ` (${r.count.toLocaleString()} votes)` : ''}`])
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

{#if q.error}
	<Alert>Hyper could not load this Item: {q.error.message}</Alert>
{:else if item}
	<section class="relative flex min-h-[440px] items-end overflow-hidden rounded-hero bg-raised">
		{#if backdrop}
			<div class="absolute inset-0"><BlurImage src={backdrop.url} blurhash={backdrop.blurhash} class="h-full w-full" /></div>
		{/if}
		<div class="absolute inset-0 bg-on-accent/60"></div>
		<div class="relative flex w-full flex-wrap items-end gap-7 p-6 md:p-8">
			{#if item.cover}
				<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="aspect-[2/3] w-[170px] shrink-0 rounded-cover" />
			{/if}
			<div class="flex min-w-0 flex-[1_1_380px] flex-col gap-3.5">
				<MediaBadge type={item.mediaType} size={40} />
				<h1 class="font-display text-4xl leading-none font-bold md:text-[56px]">{item.name}</h1>
				{#if item.originalName}<p class="text-soft">{item.originalName}</p>{/if}
				{#if item.tagline}<p class="text-soft italic">{item.tagline}</p>{/if}
				<div class="flex flex-wrap items-center gap-2 text-sm text-soft">
					<span>{formatDate(item.primaryReleaseDate, item.primaryReleasePrecision)}</span>
					{#if d?.runtime}<span aria-hidden="true">·</span><span>{runtime(d.runtime)}</span>{/if}
					{#if d?.ageRatings?.[0]}
						<span class="rounded-[6px] border border-white/25 px-2 py-0.5 text-xs" title="{d.ageRatings[0].system} age rating">{d.ageRatings[0].rating}</span>
					{/if}
					{#each item.genres ?? [] as g (g)}
						<span class="rounded-full bg-white/8 px-2.5 py-1">{g}</span>
					{/each}
				</div>
			</div>
			<div class="flex flex-col items-start gap-3.5 md:items-end">
				{#if item.mediaType === 'series' && item.nextEpisode?.localDay}
					<span class="text-sm text-soft">Next: {episodeCode(item.nextEpisode)}</span>
					<Countdown date={item.nextEpisode.localDay} precision={item.nextEpisode.precision} {today} hero />
				{:else if item.mediaType === 'series'}
					{#if status}<span class="rounded-full bg-white/8 px-4 py-2 text-sm font-medium">{status}</span>{/if}
				{:else}
					<Countdown date={item.primaryReleaseDate} precision={item.primaryReleasePrecision} {today} hero />
				{/if}
				<div class="flex gap-2.5">
					<IconButton
						name="check"
						label={item.tracked ? 'Tracked' : 'Track'}
						aria-pressed={item.tracked}
						solid={item.tracked}
						onclick={() => toggleTracked(item.name, item.tracked)}
						disabled={track.isPending}
					/>
					{#if collections.data?.items.length}
						<span
							class="relative inline-flex size-12 items-center justify-center rounded-full bg-white/12 text-ink focus-within:outline-2 focus-within:outline-action hover:bg-white/20"
							title="Add to Collection"
						>
							<Icon name="collectionAdd" stroke={2} />
							<select
								aria-label="Add to Collection"
								class="absolute inset-0 cursor-pointer opacity-0"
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
						</span>
					{/if}
					<IconButton name="calendarAdd" label="Add to calendar" href="/api/items/{item.id}/calendar.ics" download />
				</div>
				{#if addTo.isSuccess}<span role="status" class={ui.ok}>Added.</span>{/if}
				{#if track.error || addTo.error || removeFrom.error}<span role="alert" class="inline-flex items-center gap-1.5 text-sm text-error"
						><Icon name="error" size={16} />{(track.error ?? addTo.error ?? removeFrom.error)?.message}</span
					>{/if}
				{#if inCollections.length}
					<ul class="flex flex-wrap gap-2 text-sm" aria-label="Collections">
						{#each inCollections as c (c.id)}
							<li class="flex items-center gap-1.5 rounded-full bg-white/8 py-1 pr-1 pl-3">
								<Icon name="collection" size={14} />
								<a href="/collections/{c.id}" class="hover:underline">{c.name}</a>
								<button onclick={() => removeFrom.mutate(c.id)} aria-label="Remove from {c.name}" title="Remove from {c.name}" class="rounded-full p-1 text-muted hover:text-ink">
									<Icon name="close" size={14} />
								</button>
							</li>
						{/each}
					</ul>
				{/if}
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
			{#if item.summary}<p class="max-w-[680px] leading-relaxed whitespace-pre-line text-soft">{item.summary}</p>{/if}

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
						{@render releaseRows(item.releases)}
					{/if}
				</section>
			{/if}

			{#if d?.videos?.some((v) => isWebUrl(v.url)) || d?.screenshots?.length || (d?.artwork?.length ?? 0) > 1}
				<section>
					{@render heading('play', 'Media')}
					<div class="grid grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-3">
						{#each d?.videos?.filter((v) => isWebUrl(v.url)) ?? [] as v (v.url)}
							<a href={v.url} target="_blank" rel="noopener noreferrer" class="flex flex-col gap-1.5 text-sm">
								<span class="relative flex aspect-video items-center justify-center overflow-hidden rounded-cover bg-raised">
									{#if v.thumbnail}<span class="absolute inset-0"><BlurImage src={v.thumbnail.url} blurhash={v.thumbnail.blurhash} alt="" class="h-full w-full" /></span>{/if}
									<span class="relative flex size-12 items-center justify-center rounded-full bg-on-accent/80"><Icon name="play" /></span>
								</span>
								<span>{v.name}{#if v.type}<span class="text-muted"> · {v.type}</span>{/if}</span>
							</a>
						{/each}
						{#each [...(d?.screenshots ?? []), ...(d?.artwork?.slice(1) ?? [])] as img (img.url)}
							<a href={img.url} target="_blank" rel="noopener noreferrer" aria-label="Open image" title="Open image">
								<BlurImage src={img.url} blurhash={img.blurhash} alt="" class="aspect-video rounded-cover" />
							</a>
						{/each}
					</div>
				</section>
			{/if}

			{#if d?.cast?.length}
				<section>
					{@render heading('cast', 'Cast')}
					<ul class="grid grid-cols-[repeat(auto-fill,minmax(110px,1fr))] gap-4">
						{#each d.cast as c, i (i)}
							<li class="flex flex-col items-center gap-2 text-center">
								<span class="flex size-[72px] items-center justify-center rounded-full bg-raised text-muted"><Icon name="user" size={26} /></span>
								<span class="text-[13px] font-medium">{c.name}</span>
								{#if c.role}<span class="text-xs text-muted">{c.role}</span>{/if}
							</li>
						{/each}
					</ul>
				</section>
			{/if}

			{#if related.length}
				<section>
					{@render heading('library', 'Related')}
					{#each related as [relation, items] (relation)}
						<h3 class="mt-4 mb-3 text-sm text-muted">{relationLabel[relation]}</h3>
						<ul class="grid grid-cols-[repeat(auto-fill,minmax(130px,1fr))] gap-5">
							{#each items ?? [] as r (r.id)}
								<li>
									<a href={itemHref(r.id)} onmouseenter={() => prefetch(r.id)} onfocus={() => prefetch(r.id)} class="group flex flex-col gap-2 text-sm">
										<span class="relative block aspect-[2/3] overflow-hidden rounded-cover bg-raised">
											{#if r.cover}<BlurImage src={r.cover} blurhash={r.coverBlurhash} alt="" class="h-full w-full" />{/if}
											<span class="absolute top-2 left-2"><MediaBadge type={r.mediaType} /></span>
											<span class="absolute bottom-2 left-2"><Countdown date={r.primaryReleaseDate} precision={r.primaryReleasePrecision} {today} overlay /></span>
										</span>
										<span class="font-medium group-hover:underline">{r.name}</span>
									</a>
								</li>
							{/each}
						</ul>
					{/each}
				</section>
			{/if}
		</div>

		<aside aria-label="Facts" class="flex w-full flex-[1_1_280px] flex-col gap-1.5 md:max-w-[340px] {ui.panel}">
			{#if facts.length}
				<dl class="flex flex-col gap-1">
					{#each facts as [icon, label, value] (label)}
						<div class="flex min-h-11 items-center gap-3">
							<dt title={label} class="flex size-9 shrink-0 items-center justify-center rounded-[12px] bg-raised text-soft">
								<span class="sr-only">{label}</span><Icon name={icon} size={18} />
							</dt>
							<dd class="text-sm">{value}</dd>
						</div>
					{/each}
				</dl>
			{/if}
			{#if d?.links?.some((l) => isWebUrl(l.url))}
				<div class="mt-2.5 flex flex-wrap gap-2 border-t border-line pt-3.5">
					{#each d.links.filter((l) => isWebUrl(l.url)) as l (l.url)}
						<a href={l.url} target="_blank" rel="noopener noreferrer" class="flex min-h-10 items-center gap-1.5 rounded-full bg-raised px-3.5 text-[13px] text-soft hover:text-ink">
							{l.name}<Icon name="external" size={13} />
						</a>
					{/each}
				</div>
			{/if}
			<p class="mt-2.5 text-xs text-muted">
				Source: {item.source.toUpperCase()}{#if item.refreshedAt}<br />Refreshed {unixDate(item.refreshedAt)}{/if}
			</p>
		</aside>
	</div>
{/if}
