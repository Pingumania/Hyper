<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Agenda, ChangeGroup, MediaType } from '#lib/api/types.ts';
	import BlurImage from '#lib/BlurImage.svelte';
	import { releaseLabel } from '#lib/changes.ts';
	import { formatDate, todayIn } from '#lib/dates.ts';
	import { discoverQuery } from '#lib/discover.ts';
	import { calendarGroups, discoverUpcoming, headline, nextUp } from '#lib/home.ts';
	import { dateStatus } from '#lib/item.ts';
	import { libraryActions } from '#lib/library.ts';
	import { mediaLabel, ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Countdown from '#lib/ui/Countdown.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const today = $derived(todayIn(me.data?.timeZone || undefined));

	const agendaQuery = (type: MediaType | '') => ({
		queryKey: ['calendar', 'agenda', type],
		queryFn: () => api.get<Agenda>('/api/calendar/agenda' + (type ? '?type=' + type : ''))
	});
	const agenda = createQuery(() => agendaQuery(''));
	let type = $state<MediaType | ''>('');
	const filtered = createQuery(() => agendaQuery(type));
	const changes = createQuery(() => ({ queryKey: ['changes'], queryFn: () => api.get<ChangeGroup[]>('/api/changes') }));
	const mediaTypes: MediaType[] = ['movie', 'series', 'game'];
	const discover = mediaTypes.map((t) => createQuery(() => discoverQuery(api, 'upcoming', t)));

	const next = $derived(nextUp(agenda.data?.entries ?? [], today));
	const groups = $derived(calendarGroups(filtered.data ?? { entries: [], later: [] }));
	const counts = $derived(headline(agenda.data?.entries ?? [], changes.data ?? [], today));
	const recent = $derived((changes.data ?? []).slice(0, 5));
	const suggestions = $derived(discoverUpcoming(discover.map((q) => q.data ?? []), today));

	const actions = libraryActions(client, api);
	const track = createMutation(() => ({
		mutationFn: (id: number) => actions.track(id),
		onSuccess: () => client.invalidateQueries({ queryKey: ['calendar'] })
	}));

	const filters: { type: MediaType | ''; label: string }[] = [
		{ type: '', label: 'All' },
		{ type: 'movie', label: 'Movies' },
		{ type: 'series', label: 'Series' },
		{ type: 'game', label: 'Games' }
	];
	const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;
</script>

<div class="flex flex-col gap-9">
	<header class="flex flex-col gap-1.5">
		<h1 class={ui.h1}>Coming up</h1>
		{#if agenda.data && changes.data}
			<p class="text-[15px] text-muted">
				{plural(counts.soon, 'Release')} in the next 7 days · {plural(counts.changed, 'Item')} with date changes this week
			</p>
		{/if}
	</header>

	<section class="flex flex-col gap-4" aria-labelledby="next-up">
		<h2 id="next-up" class={ui.h2}>Next up</h2>
		{#if agenda.error}
			<Alert>{agenda.error.message}</Alert>
		{:else if agenda.data && next.length === 0}
			<p class={ui.muted}>No exact release dates ahead in your Library. Track an Item to see it here.</p>
		{/if}
		<ul class="grid grid-cols-[repeat(auto-fill,minmax(300px,1fr))] gap-5">
			{#each next as n (n.entry.itemId)}
				<li>
					<a href="/items/{n.entry.itemId}" class="group flex gap-4 rounded-row bg-surface p-4 hover:bg-raised">
						<span class="block h-[126px] w-[84px] shrink-0 overflow-hidden rounded-tag bg-raised">
							{#if n.entry.cover}<BlurImage src={n.entry.cover} blurhash={n.entry.coverBlurhash} alt="" class="h-full w-full" />{/if}
						</span>
						<span class="flex min-w-0 flex-1 flex-col gap-1.5">
							<MediaBadge type={n.entry.mediaType} size={28} />
							<span class="truncate font-semibold group-hover:underline" title={n.entry.name}>{n.entry.name}</span>
							<span class="mt-0.5 flex items-baseline gap-2 {n.days <= 14 ? 'text-action' : 'text-ink'}">
								{#if n.days === 0}
									<span class="font-display text-[34px] leading-none font-semibold">Today</span>
								{:else}
									<span class="font-display text-[34px] leading-none font-semibold tabular-nums">{n.days}</span>
									<span class="text-sm">{n.days === 1 ? 'day' : 'days'}</span>
								{/if}
							</span>
							<span class="text-[13px] text-muted">{formatDate(n.entry.date, 'day')}</span>
							{#if n.where}<span class="truncate text-xs text-muted">{n.where}</span>{/if}
						</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>

	<div class="flex flex-wrap items-start gap-8">
		<section class="flex min-w-0 flex-[999_1_520px] flex-col gap-4" aria-labelledby="release-calendar">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<h2 id="release-calendar" class={ui.h2}>Release calendar</h2>
				<div role="group" aria-label="Media type" class={ui.segmented}>
					{#each filters as f (f.type)}
						<button type="button" aria-pressed={type === f.type} onclick={() => (type = f.type)} class={ui.segment}>{f.label}</button>
					{/each}
				</div>
			</div>
			{#if filtered.error}
				<Alert>{filtered.error.message}</Alert>
			{:else if filtered.data && groups.length === 0}
				<p class={ui.muted}>Nothing upcoming in your Library.</p>
			{/if}
			{#each groups as g (g.label)}
				<div class="flex flex-col gap-1">
					<h3 class="border-b border-line py-2 font-sans text-[11px] font-semibold tracking-[0.08em] text-muted uppercase">{g.label}</h3>
					<ul>
						{#each g.rows as r (`${r.entry.itemId} ${r.entry.date} ${r.entry.precision}`)}
							<li>
								<a href="/items/{r.entry.itemId}" class="flex items-center gap-4 rounded-row px-2 py-2.5 hover:bg-surface">
									<span class="flex w-12 shrink-0 flex-col items-center leading-tight">
										<span class="font-display text-[22px] font-semibold">{r.day}</span>
										{#if r.weekday}<span class="text-[11px] text-muted">{r.weekday}</span>{/if}
									</span>
									<span class="block h-12 w-8 shrink-0 overflow-hidden rounded-[5px] bg-raised">
										{#if r.entry.cover}<BlurImage src={r.entry.cover} blurhash={r.entry.coverBlurhash} alt="" class="h-full w-full" />{/if}
									</span>
									<span class="flex min-w-0 flex-1 flex-col gap-0.5">
										<span class="truncate text-sm font-medium">{r.entry.name}</span>
										<span class="truncate text-xs text-muted">{[mediaLabel[r.entry.mediaType], r.where].filter(Boolean).join(' · ')}</span>
									</span>
									<Countdown date={r.entry.date} precision={r.entry.precision} {today} />
								</a>
							</li>
						{/each}
					</ul>
				</div>
			{/each}
		</section>

		<aside aria-labelledby="date-changes" class="flex max-w-[380px] min-w-0 flex-[1_1_300px] flex-col gap-4 {ui.panel}">
			<div class="flex items-baseline justify-between gap-2">
				<h2 id="date-changes" class={ui.h2}>Date changes</h2>
				<a href="/changes" class="text-sm text-action hover:underline">All</a>
			</div>
			{#if changes.error}
				<Alert>{changes.error.message}</Alert>
			{:else if changes.data && recent.length === 0}
				<p class={ui.muted}>No date changes in the last 30 days.</p>
			{/if}
			{#each recent as g (`${g.itemId} ${g.day}`)}
				{@const c = g.changes.at(-1)}
				<div class="flex flex-col gap-1.5 border-t border-line pt-3.5">
					<div class="flex items-center justify-between gap-2">
						<a href="/items/{g.itemId}" class="truncate text-sm font-medium hover:underline">{g.name}</a>
						{#if g.removed}
							<Badge name="removed" label="Removed" tone={ui.error} size={28} />
						{:else if c}
							<StatusBadge status={dateStatus({ date: c.newDate, precision: c.newPrecision || 'tba', history: [c] })} />
						{/if}
					</div>
					{#if c}
						<span class="flex flex-wrap items-center gap-1.5 text-[13px] text-soft">
							<span class="text-muted line-through">{formatDate(c.oldDate, c.oldPrecision)}</span>
							<span aria-hidden="true" class="text-muted"><Icon name="next" size={14} /></span>
							<span class="sr-only">to</span>
							<span class={c.newPrecision === '' ? 'text-error' : ''}>{formatDate(c.newDate, c.newPrecision)}</span>
						</span>
					{/if}
					<span class="text-xs text-muted">
						{[c ? releaseLabel(c) : '', `changed ${formatDate(g.day, 'day')}`].filter(Boolean).join(' · ')}
					</span>
				</div>
			{/each}
		</aside>
	</div>

	<section class="flex flex-col gap-4" aria-labelledby="discover-upcoming">
		<div class="flex flex-col gap-1">
			<h2 id="discover-upcoming" class={ui.h2}>Discover upcoming</h2>
			<p class="text-[13px] text-muted">Not tracked yet, releasing in the next 3 months</p>
		</div>
		{#if track.error}<Alert>Could not track: {track.error.message}</Alert>{/if}
		{#if discover.every((q) => q.data) && suggestions.length === 0}
			<p class={ui.muted}>Nothing new in the upcoming Discover lists; they refresh every 6 hours.</p>
		{/if}
		<ul class="grid grid-cols-[repeat(auto-fill,minmax(150px,1fr))] gap-x-4 gap-y-5">
			{#each suggestions as item (item.id)}
				<li class="flex min-w-0 flex-col gap-2">
					<a href="/items/{item.id}" class="group flex flex-col gap-2">
						<span class="relative block aspect-[2/3] overflow-hidden rounded-cover bg-raised">
							{#if item.cover}<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="h-full w-full" />{/if}
							<span class="absolute top-2.5 left-2.5"><MediaBadge type={item.mediaType} /></span>
							<span class="absolute bottom-2.5 left-2.5">
								<Countdown date={item.primaryReleaseDate} precision={item.primaryReleasePrecision} {today} overlay />
							</span>
						</span>
						<span class="truncate text-sm font-medium group-hover:underline" title={item.name}>{item.name}</span>
					</a>
					<button type="button" class={ui.quiet} disabled={track.isPending} onclick={() => track.mutate(item.id)}>
						<Icon name="plus" size={16} />Track
					</button>
				</li>
			{/each}
		</ul>
	</section>
</div>
