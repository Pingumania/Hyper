<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Agenda, CalendarEntry, Feed, MediaType } from '#lib/api/types.ts';
	import { entryLabel, feedUrl, monthGrid, shiftMonth, today } from '#lib/calendar.ts';
	import { formatDate } from '#lib/dates.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const now = $derived(today(me.data?.timeZone ?? ''));

	const views = ['month', 'year', 'agenda'] as const;
	const types: { value: MediaType | ''; label: string }[] = [
		{ value: '', label: 'All' },
		{ value: 'movie', label: 'Movies' },
		{ value: 'series', label: 'Series' },
		{ value: 'game', label: 'Games' }
	];
	const weekdays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
	const monthNames = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

	let view = $state<(typeof views)[number]>('month');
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

	let feed = $state('');
	let feedType = $state<MediaType | ''>('');
	let copied = $state(false);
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

{#snippet entryRow(e: CalendarEntry)}
	<a href="/items/{e.itemId}" class="flex items-center gap-4 px-3 py-2.5 hover:bg-raised {ui.row}">
		<span class="w-28 shrink-0 font-display font-semibold tabular-nums">{formatDate(e.date, e.precision)}</span>
		<MediaBadge type={e.mediaType} />
		<span class="min-w-0 flex-1 truncate text-sm font-medium">{entryLabel(e)}</span>
	</a>
{/snippet}

<h1 class="mb-5 {ui.h1}">Calendar</h1>

<div class="mb-6 flex flex-wrap items-center gap-3">
	<div role="group" aria-label="View" class={ui.segmented}>
		{#each views as v (v)}
			<button onclick={() => (view = v)} aria-pressed={view === v} class="{ui.segment} capitalize">{v}</button>
		{/each}
	</div>
	<select bind:value={type} aria-label="Media type" class="h-11 rounded-full bg-surface px-4 text-sm text-soft">
		{#each types as t (t.value)}
			<option value={t.value}>{t.label}</option>
		{/each}
	</select>
	{#if view !== 'agenda'}
		{@const step = view === 'month' ? 1 : 12}
		<div class="flex items-center gap-2 md:ml-auto">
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
	<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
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
	{@const groups = [{ title: 'Upcoming', es: agendaQ.data.entries }, { title: 'Later', es: agendaQ.data.later }]}
	{#each groups as g (g.title)}
		<section class="mb-8 flex max-w-3xl flex-col gap-1.5">
			<h2 class="mb-1.5 {ui.h2}">{g.title}</h2>
			{#each g.es as e (e.itemId + entryLabel(e) + e.date)}
				{@render entryRow(e)}
			{:else}
				<p class={ui.muted}>No Releases</p>
			{/each}
		</section>
	{/each}
{/if}

<section class="mt-10 max-w-2xl {ui.panel}">
	<h2 class="mb-1.5 flex items-center gap-2.5 {ui.h2}"><span class="text-action"><Icon name="feed" /></span>Feed</h2>
	<p class="mb-4 {ui.muted}">
		Subscribe to your Feed in any calendar app to see the day-precision Releases of your Library. Hyper shows the URL only once; a new URL revokes
		the earlier one.
	</p>
	{#if shownFeed}
		<select bind:value={feedType} aria-label="Feed media type" class="mb-3 h-10 rounded-full bg-raised px-4 text-sm text-soft">
			{#each types as t (t.value)}
				<option value={t.value}>{t.label}</option>
			{/each}
		</select>
		<div class="mb-4 flex gap-2">
			<input readonly value={shownFeed} aria-label="Feed URL" class="min-w-0 flex-1 {ui.field}" onfocus={(e) => e.currentTarget.select()} />
			<IconButton name={copied ? 'check' : 'copy'} label={copied ? 'Copied' : 'Copy'} size={44} onclick={copy} />
		</div>
	{/if}
	{#if newFeed.error}
		<Alert class="mb-2">{newFeed.error.message}</Alert>
	{/if}
	<button
		onclick={() => (!hasFeed || confirm('Regenerate the Feed URL? Calendar apps using the current URL stop updating.')) && newFeed.mutate()}
		disabled={newFeed.isPending}
		class={ui.primary}>{hasFeed ? 'Regenerate Feed URL' : 'Get Feed URL'}</button
	>
</section>
