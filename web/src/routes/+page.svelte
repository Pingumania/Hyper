<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { Popover } from 'bits-ui';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Agenda, CalendarEntry, ChangeGroup, Feed, MediaType } from '#lib/api/types.ts';
	import BlurImage from '#lib/BlurImage.svelte';
	import { calendarGroups, entryLabel, feedUrl, monthGrid, shiftMonth, today } from '#lib/calendar.ts';
	import { releaseLabel } from '#lib/changes.ts';
	import { formatDate } from '#lib/dates.ts';
	import { dateStatus } from '#lib/item.ts';
	import { mediaLabel, mediaPlural, mediaText, mediaTypes, ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Countdown from '#lib/ui/Countdown.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const now = $derived(today(me.data?.timeZone ?? ''));

	const views = ['agenda', 'month', 'year'] as const;
	const types: (MediaType | '')[] = ['', ...mediaTypes];
	const typeName = (t: MediaType | '') => (t ? mediaPlural[t] : 'All');
	const weekdays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
	const monthNames = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

	let view = $state<(typeof views)[number]>('agenda');
	let type = $state<MediaType | ''>('');
	let month = $state('');
	const shownMonth = $derived(month || now.slice(0, 7));
	const year = $derived(shownMonth.slice(0, 4));

	const typeParam = $derived(type ? '&type=' + type : '');
	const monthQ = createQuery(() => ({
		queryKey: ['calendar', 'month', shownMonth, type],
		queryFn: () => api.get<CalendarEntry[]>(`/api/calendar/month?month=${shownMonth}${typeParam}`),
		enabled: view === 'month'
	}));
	const yearQ = createQuery(() => ({
		queryKey: ['calendar', 'year', year, type],
		queryFn: () => api.get<CalendarEntry[]>(`/api/calendar/year?year=${year}${typeParam}`),
		enabled: view === 'year'
	}));
	const agendaQ = createQuery(() => ({
		queryKey: ['calendar', 'agenda', type],
		queryFn: () => api.get<Agenda>('/api/calendar/agenda' + (type ? '?type=' + type : '')),
		enabled: view === 'agenda'
	}));
	const current = $derived(view === 'month' ? monthQ : view === 'year' ? yearQ : agendaQ);
	const grid = $derived(monthGrid(shownMonth, monthQ.data ?? []));
	const groups = $derived(calendarGroups(agendaQ.data ?? { entries: [], later: [] }, now));

	const changes = createQuery(() => ({
		queryKey: ['changes'],
		queryFn: () => api.get<ChangeGroup[]>('/api/changes'),
		enabled: view === 'agenda'
	}));
	const recent = $derived((changes.data ?? []).slice(0, 5));

	let feed = $state('');
	let feedType = $state<MediaType | ''>('');
	let copied = $state(false);
	let feedAnchor = $state<HTMLElement>();
	const newFeed = createMutation(() => ({
		mutationFn: () => api.send<Feed>('POST', '/api/feed'),
		onSuccess: (f: Feed) => {
			feed = f.url;
			copied = false;
			client.invalidateQueries({ queryKey: meQuery.queryKey });
		}
	}));
	const hasFeed = $derived(!!feed || !!me.data?.hasFeed);
	const shownFeed = $derived(feed && feedUrl(feed, feedType));

	async function copy() {
		await navigator.clipboard.writeText(shownFeed);
		copied = true;
	}

	function monthTitle(m: string) {
		return `${monthNames[Number(m.slice(5)) - 1]} ${m.slice(0, 4)}`;
	}
</script>

{#snippet entryLink(e: CalendarEntry, showDate: boolean)}
	<a href="/items/{e.itemId}" class="flex min-w-0 items-center gap-1.5 rounded-tag px-1 py-0.5 hover:bg-raised" title={entryLabel(e)}>
		<MediaBadge type={e.mediaType} size={20} />
		{#if showDate}<span class="shrink-0 text-muted tabular-nums">{formatDate(e.date, e.precision)}</span>{/if}
		<span class="truncate">{entryLabel(e)}</span>
	</a>
{/snippet}

<header class="mb-5 flex items-center gap-4">
	<h1 class={ui.h1}>Calendar</h1>
	<Popover.Root>
		<Popover.Trigger>
			{#snippet child({ props })}
				<!-- The popover hangs on this fixed box: the button shrinks while pressed and would shift it. -->
				<div bind:this={feedAnchor} class="flex"><IconButton {...props} name="feed" label="Feed" size={40} /></div>
			{/snippet}
		</Popover.Trigger>
		<Popover.Portal>
			<Popover.Content
				customAnchor={feedAnchor}
				align="start"
				sideOffset={6}
				collisionPadding={8}
				aria-label="Feed"
				class="z-40 flex max-h-(--bits-popover-content-available-height) w-180 max-w-[calc(100vw-1rem)] flex-col gap-3 overflow-y-auto rounded-row border border-line bg-surface p-4 text-ink"
			>
				<p class={ui.muted}>
					Subscribe to your Feed in any calendar app to see the day-precision Releases of your Library. Hyper shows the URL only once; a new URL
					revokes the earlier one.
				</p>
				{#if newFeed.error}
					<Alert>{newFeed.error.message}</Alert>
				{/if}
				<button
					onclick={() => (!hasFeed || confirm('Regenerate the Feed URL? Calendar apps using the current URL stop updating.')) && newFeed.mutate()}
					disabled={newFeed.isPending}
					class={ui.quiet}>{hasFeed ? 'Regenerate Feed URL' : 'Get Feed URL'}</button
				>
				{#if shownFeed}
					<Select value={feedType} onchange={(v) => (feedType = v)} label="Feed media type" options={types.map((t) => ({ value: t, label: typeName(t) }))} class={ui.select} />
					<div class="flex gap-2">
						<output aria-label="Feed URL" class="flex min-h-11 min-w-0 flex-1 items-center rounded-row border border-line px-4 py-2 text-sm break-all select-all">{shownFeed}</output>
						<IconButton name={copied ? 'check' : 'copy'} label={copied ? 'Copied' : 'Copy'} size={44} onclick={copy} />
					</div>
				{/if}
			</Popover.Content>
		</Popover.Portal>
	</Popover.Root>
</header>

<div class="mb-6 flex flex-wrap items-center gap-3">
	<div role="group" aria-label="View" class={ui.segmented}>
		{#each views as v (v)}
			<button onclick={() => (view = v)} aria-pressed={view === v} class="{ui.segment} capitalize">{v}</button>
		{/each}
	</div>
	<div role="group" aria-label="Media type" class={ui.segmented}>
		{#each types as t (t)}
			<button onclick={() => (type = t)} aria-pressed={type === t} class="{ui.segment} gap-2">
				{#if t}<span class={mediaText[t]}><Icon name={t} size={20} /></span>{/if}{typeName(t)}
			</button>
		{/each}
	</div>
	{#if view !== 'agenda'}
		{@const step = view === 'month' ? 1 : 12}
		<div class="flex flex-wrap items-center gap-2 md:ml-auto">
			<IconButton name="prev" label="Previous {view}" size={40} onclick={() => (month = shiftMonth(shownMonth, -step))} />
			<span class="min-w-36 text-center font-display text-lg font-semibold">{view === 'month' ? monthTitle(shownMonth) : year}</span>
			<IconButton name="next" label="Next {view}" size={40} onclick={() => (month = shiftMonth(shownMonth, step))} />
			<button onclick={() => (month = '')} class={ui.quiet}>Today</button>
		</div>
	{/if}
</div>

{#if current.error}
	<Alert>{current.error.message}</Alert>
{:else if view === 'month' && monthQ.data}
	{#each grid.banners as e (e.itemId + entryLabel(e))}
		<div class="mb-1.5 rounded-row bg-surface px-2 py-1.5 text-sm">{@render entryLink(e, false)}</div>
	{/each}
	<div class="grid grid-cols-7 gap-px overflow-hidden rounded-panel bg-raised text-sm">
		{#each weekdays as d (d)}
			<div class="bg-surface px-2 py-1.5 text-xs font-semibold tracking-wide text-muted uppercase">{d}</div>
		{/each}
		{#each grid.weeks.flat() as d (d.date)}
			<div class="min-h-24 min-w-0 bg-ground p-1 {d.inMonth ? '' : 'opacity-40'}">
				<div class="mb-1 px-1 font-display text-sm {d.date === now ? 'font-bold text-action' : 'text-muted'}">{d.day}</div>
				{#each d.entries as e (e.itemId + entryLabel(e))}
					{@render entryLink(e, false)}
				{/each}
			</div>
		{/each}
	</div>
{:else if view === 'year' && yearQ.data}
	<div class="grid grid-cols-[repeat(auto-fill,minmax(min(300px,100%),1fr))] gap-4">
		{#each monthNames as name, i (name)}
			{@const m = `${year}-${String(i + 1).padStart(2, '0')}`}
			{@const es = yearQ.data.filter((e) => e.date.startsWith(m))}
			<section class={ui.panel}>
				<h2 class="mb-2 font-display font-semibold"><button onclick={() => ((month = m), (view = 'month'))} class="hover:text-action">{name}</button></h2>
				{#each es as e (e.itemId + entryLabel(e) + e.date)}
					<div class="text-sm">{@render entryLink(e, true)}</div>
				{:else}
					<p class={ui.muted}>No Releases</p>
				{/each}
			</section>
		{/each}
	</div>
{:else if view === 'agenda' && agendaQ.data}
	<div class="flex flex-wrap items-start gap-8">
		<div class="flex min-w-0 flex-[999_1_520px] flex-col gap-5">
			{#each groups as g (g.label)}
				<div class="flex flex-col gap-1">
					<h2 class="border-b border-line py-2 font-sans text-[11px] font-semibold tracking-[0.08em] text-muted uppercase">{g.label}</h2>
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
									<Countdown date={r.entry.date} precision={r.entry.precision} today={now} />
								</a>
							</li>
						{/each}
					</ul>
				</div>
			{:else}
				<div>
					<p class={ui.muted}>Nothing upcoming in your Library. Track an Item to see it here.</p>
					<a href="/discover?type={type}" class="mt-4 {ui.quiet}"><Icon name="discover" size={20} />Open Discover</a>
				</div>
			{/each}
		</div>

		<aside aria-labelledby="date-changes" class="flex min-w-0 flex-[1_1_300px] flex-col gap-4 {ui.panel}">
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
{/if}
