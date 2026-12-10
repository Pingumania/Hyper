<script lang="ts">
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { ItemSummary } from '#lib/api/types.ts';
	import { libraryActions } from '#lib/library.ts';
	import { searchPath } from '#lib/search.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';

	/** "Add title": searches Hyper and the providers and tracks the picked Item. */
	const actions = libraryActions(useQueryClient(), api);
	let dialog = $state<HTMLDialogElement>();
	let q = $state('');
	let submitted = $state('');
	let failed = $state('');

	const results = createQuery(() => ({
		queryKey: ['search', submitted, { scope: 'everywhere' }, ''],
		queryFn: () => api.get<ItemSummary[]>(searchPath(submitted, { scope: 'everywhere' }, '', false)),
		enabled: submitted !== ''
	}));

	async function track(item: ItemSummary) {
		failed = '';
		try {
			await actions.track(item.id);
		} catch (err) {
			failed = err instanceof Error ? err.message : String(err);
		}
	}
</script>

<button type="button" class={ui.primary} onclick={() => dialog?.showModal()}><Icon name="plus" size={16} stroke={2.2} />Add title</button>

<dialog
	bind:this={dialog}
	aria-labelledby="add-title"
	class="m-auto w-[min(560px,calc(100vw-2rem))] rounded-panel bg-surface p-5 text-ink backdrop:bg-black/60"
>
	<div class="mb-4 flex items-center justify-between gap-3">
		<h2 id="add-title" class={ui.h2}>Add title</h2>
		<IconButton name="close" label="Close" size={36} onclick={() => dialog?.close()} />
	</div>
	<form class="mb-4 flex gap-2" onsubmit={(e) => (e.preventDefault(), (submitted = q.trim()))}>
		<input type="search" bind:value={q} aria-label="Search movies, series and games" placeholder="Search movies, series and games" class="min-w-0 flex-1 {ui.field}" />
		<button class={ui.quiet} disabled={!q.trim()}><Icon name="search" size={16} />Search</button>
	</form>
	{#if failed}<Alert class="mb-3">Could not track: {failed}</Alert>{/if}
	{#if results.error}
		<Alert>{results.error.message}</Alert>
	{:else if results.isFetching}
		<p class={ui.muted}>Searching…</p>
	{:else if results.data}
		<ul class="flex max-h-[60vh] flex-col gap-1 overflow-y-auto">
			{#each results.data as item (item.id)}
				<li class="flex items-center gap-3 rounded-row px-2 py-1.5 hover:bg-raised">
					{#if item.cover}<img src={item.cover} alt="" class="h-12 w-8 rounded-tag object-cover" />{:else}<span class="h-12 w-8 rounded-tag bg-raised"></span>{/if}
					<MediaBadge type={item.mediaType} size={28} />
					<a href="/items/{item.id}" onclick={() => dialog?.close()} class="min-w-0 flex-1 truncate text-sm font-medium hover:underline">{item.name}</a>
					{#if item.primaryReleaseDate}<span class="text-sm text-muted tabular-nums">{item.primaryReleaseDate.split('-')[0]}</span>{/if}
					{#if item.tracked}
						<Badge name="check" label="Tracked" tone="bg-action text-on-accent" size={36} />
					{:else}
						<IconButton name="plus" label="Track {item.name}" size={36} onclick={() => track(item)} />
					{/if}
				</li>
			{:else}
				<li class={ui.muted}>No Items found</li>
			{/each}
		</ul>
	{/if}
</dialog>
