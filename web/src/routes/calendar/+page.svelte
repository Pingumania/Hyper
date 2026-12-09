<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Agenda, CalendarEntry, Feed, MediaType } from '#lib/api/types.ts';
	import { entryLabel, feedUrl, monthGrid, shiftMonth, today } from '#lib/calendar.ts';
	import { formatDate } from '#lib/dates.ts';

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
	<a href="/items/{e.itemId}" class="block truncate hover:text-white" title={entryLabel(e)}>
		{#if showDate}<span class="text-zinc-500 tabular-nums">{formatDate(e.date, e.precision)}</span>{/if}
		{entryLabel(e)}
	</a>
{/snippet}

<h1 class="mb-4 text-2xl font-semibold">Calendar</h1>

<div class="mb-4 flex flex-wrap items-center gap-4">
	<div role="group" aria-label="View" class="flex gap-1">
		{#each views as v (v)}
			<button
				onclick={() => (view = v)}
				aria-pressed={view === v}
				class="rounded px-3 py-1.5 text-sm capitalize text-zinc-300 hover:bg-zinc-800 aria-pressed:bg-zinc-800 aria-pressed:text-white">{v}</button
			>
		{/each}
	</div>
	<label class="flex items-center gap-2 text-sm">
		Media type
		<select bind:value={type} class="rounded border border-zinc-700 bg-zinc-900 px-2 py-1">
			{#each types as t (t.value)}
				<option value={t.value}>{t.label}</option>
			{/each}
		</select>
	</label>
	{#if view !== 'agenda'}
		{@const step = view === 'month' ? 1 : 12}
		<div class="ml-auto flex items-center gap-2">
			<button onclick={() => (month = shiftMonth(shownMonth, -step))} aria-label="Previous {view}" class="rounded px-2 py-1 hover:bg-zinc-800">&larr;</button>
			<span class="min-w-36 text-center font-medium">{view === 'month' ? monthTitle(shownMonth) : year}</span>
			<button onclick={() => (month = shiftMonth(shownMonth, step))} aria-label="Next {view}" class="rounded px-2 py-1 hover:bg-zinc-800">&rarr;</button>
			<button onclick={() => (month = '')} class="rounded px-2 py-1 text-sm text-zinc-300 hover:bg-zinc-800">Today</button>
		</div>
	{/if}
</div>

{#if current.error}
	<p role="alert" class="text-red-400">{current.error.message}</p>
{:else if view === 'month' && monthQ.data}
	{#each grid.banners as e (e.itemId + entryLabel(e))}
		<div class="mb-1 rounded bg-sky-900/50 px-2 py-1 text-sm">{@render entryLink(e, false)}</div>
	{/each}
	<div class="grid grid-cols-7 gap-px overflow-hidden rounded border border-zinc-800 bg-zinc-800 text-sm">
		{#each weekdays as d (d)}
			<div class="bg-zinc-900 px-2 py-1 text-xs text-zinc-400">{d}</div>
		{/each}
		{#each grid.weeks.flat() as d (d.date)}
			<div class="min-h-24 bg-zinc-950 p-1 {d.inMonth ? '' : 'opacity-40'}">
				<div class="mb-1 text-xs {d.date === now ? 'font-bold text-sky-400' : 'text-zinc-400'}">{d.day}</div>
				{#each d.entries as e (e.itemId + entryLabel(e))}
					{@render entryLink(e, false)}
				{/each}
			</div>
		{/each}
	</div>
{:else if view === 'year' && yearQ.data}
	<div class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
		{#each monthNames as name, i (name)}
			{@const m = `${year}-${String(i + 1).padStart(2, '0')}`}
			{@const es = yearQ.data.filter((e) => e.date.startsWith(m))}
			<section>
				<h2 class="mb-1 font-medium"><button onclick={() => ((month = m), (view = 'month'))} class="hover:text-white">{name}</button></h2>
				{#each es as e (e.itemId + entryLabel(e) + e.date)}
					<div class="text-sm">{@render entryLink(e, true)}</div>
				{:else}
					<p class="text-sm text-zinc-500">No Releases</p>
				{/each}
			</section>
		{/each}
	</div>
{:else if view === 'agenda' && agendaQ.data}
	{@const groups = [{ title: 'Upcoming', es: agendaQ.data.entries }, { title: 'Later', es: agendaQ.data.later }]}
	{#each groups as g (g.title)}
		<section class="mb-6">
			<h2 class="mb-2 text-lg font-medium">{g.title}</h2>
			{#each g.es as e (e.itemId + entryLabel(e) + e.date)}
				<div class="text-sm">{@render entryLink(e, true)}</div>
			{:else}
				<p class="text-sm text-zinc-500">No Releases</p>
			{/each}
		</section>
	{/each}
{/if}

<section class="mt-10 max-w-2xl border-t border-zinc-800 pt-6">
	<h2 class="mb-1 text-lg font-medium">Feed</h2>
	<p class="mb-3 text-sm text-zinc-400">
		Subscribe to your Feed in any calendar app to see the day-precision Releases of your Library. Hyper shows the URL only once; a new URL revokes
		the earlier one.
	</p>
	{#if shownFeed}
		<label class="mb-2 flex items-center gap-2 text-sm">
			Media type
			<select bind:value={feedType} class="rounded border border-zinc-700 bg-zinc-900 px-2 py-1">
				{#each types as t (t.value)}
					<option value={t.value}>{t.label}</option>
				{/each}
			</select>
		</label>
		<div class="mb-3 flex gap-2">
			<input readonly value={shownFeed} aria-label="Feed URL" class="flex-1 rounded border border-zinc-700 bg-zinc-900 px-3 py-2 text-sm" onfocus={(e) => e.currentTarget.select()} />
			<button onclick={copy} class="rounded bg-zinc-800 px-3 py-2 text-sm hover:bg-zinc-700">{copied ? 'Copied' : 'Copy'}</button>
		</div>
	{/if}
	{#if newFeed.error}
		<p role="alert" class="mb-2 text-sm text-red-400">{newFeed.error.message}</p>
	{/if}
	<button
		onclick={() => (!hasFeed || confirm('Regenerate the Feed URL? Calendar apps using the current URL stop updating.')) && newFeed.mutate()}
		disabled={newFeed.isPending}
		class="rounded bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-500 disabled:opacity-50">{hasFeed ? 'Regenerate Feed URL' : 'Get Feed URL'}</button
	>
</section>
