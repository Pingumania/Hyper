<script lang="ts">
	import { page } from '$app/state';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { ItemSummary, MediaType } from '#lib/api/types.ts';
	import { scopeFor, searchPath, type Scope } from '#lib/search.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';

	let q = $state('');
	let settled = $state('');
	let type = $state<MediaType | ''>('');
	let open = $state(false);

	const pageScope = $derived(scopeFor(page.url.pathname));
	let choice = $state<Scope['scope']>('everywhere');
	$effect(() => {
		choice = pageScope.scope;
	});
	const scope = $derived<Scope>(choice === 'collection' && pageScope.scope === 'collection' ? pageScope : { scope: choice === 'library' ? 'library' : 'everywhere' });

	// Provider results wait until typing pauses; local results follow every keystroke.
	$effect(() => {
		const next = q;
		const t = setTimeout(() => (settled = next), 300);
		return () => clearTimeout(t);
	});

	const local = createQuery(() => ({
		queryKey: ['search', q.trim(), scope, type, 'local'],
		queryFn: () => api.get<ItemSummary[]>(searchPath(q, scope, type, true)),
		enabled: q.trim() !== '',
		placeholderData: keepPreviousData
	}));
	const everywhere = createQuery(() => ({
		queryKey: ['search', settled.trim(), scope, type],
		queryFn: () => api.get<ItemSummary[]>(searchPath(settled, scope, type, false)),
		enabled: scope.scope === 'everywhere' && settled.trim() !== ''
	}));
	const results = $derived(scope.scope === 'everywhere' && settled === q && everywhere.data ? everywhere.data : local.data);

	function close() {
		open = false;
		q = '';
	}
</script>

<search
	class="relative flex max-w-3xl flex-wrap items-center gap-2"
	onfocusin={() => (open = true)}
	onfocusout={(e) => !e.currentTarget.contains(e.relatedTarget as Node) && (open = false)}
>
	<label class="flex h-11 min-w-56 flex-1 items-center gap-2.5 rounded-row border border-line bg-surface px-3.5 text-muted focus-within:border-action">
		<Icon name="search" size={18} />
		<input
			type="search"
			bind:value={q}
			onkeydown={(e) => e.key === 'Escape' && (open = false)}
			placeholder="Search"
			aria-label="Search Items"
			class="min-w-0 flex-1 bg-transparent text-sm text-ink outline-none placeholder:text-muted"
		/>
	</label>
	<select bind:value={choice} aria-label="Search scope" class="h-11 rounded-full bg-surface px-4 text-sm text-soft">
		<option value="everywhere">Everywhere</option>
		<option value="library">Library</option>
		{#if pageScope.scope === 'collection'}<option value="collection">Collection</option>{/if}
	</select>
	<select bind:value={type} aria-label="Media type" class="h-11 rounded-full bg-surface px-4 text-sm text-soft">
		<option value="">All</option>
		<option value="movie">Movies</option>
		<option value="series">Series</option>
		<option value="game">Games</option>
	</select>
	{#if open && q.trim() && results}
		<ul class="absolute top-full right-0 left-0 z-10 mt-2 flex max-h-96 flex-col gap-1 overflow-y-auto rounded-panel border border-line bg-surface p-2">
			{#each results as item (item.id)}
				<li>
					<a href="/items/{item.id}" onclick={close} class="flex items-center gap-3 rounded-row px-2 py-1.5 text-sm hover:bg-raised focus:bg-raised">
						{#if item.cover}<img src={item.cover} alt="" class="h-12 w-8 rounded-tag object-cover" />{:else}<span class="h-12 w-8 rounded-tag bg-raised"></span>{/if}
						<span class="flex-1 font-medium text-ink">{item.name}</span>
						{#if item.primaryReleaseDate}<span class="text-muted tabular-nums">{item.primaryReleaseDate.split('-')[0]}</span>{/if}
						<MediaBadge type={item.mediaType} />
					</a>
				</li>
			{:else}
				<li class="px-3 py-2 text-sm text-muted">No Items found</li>
			{/each}
			{#if scope.scope === 'everywhere' && everywhere.isFetching}<li class="px-3 py-2 text-sm text-muted">Searching providers…</li>{/if}
			{#if everywhere.error ?? local.error}<li role="alert" class="flex items-center gap-2 px-3 py-2 text-sm text-error"><Icon name="error" size={16} />{(everywhere.error ?? local.error)?.message}</li>{/if}
		</ul>
	{/if}
</search>
