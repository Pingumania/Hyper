<script lang="ts">
	import { page } from '$app/state';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { ItemSummary, MediaType } from '#lib/api/types.ts';
	import { scopeFor, searchPath, type Scope } from '#lib/search.ts';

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
	class="relative ml-4 flex flex-1 items-center gap-1"
	onfocusin={() => (open = true)}
	onfocusout={(e) => !e.currentTarget.contains(e.relatedTarget as Node) && (open = false)}
>
	<input
		type="search"
		bind:value={q}
		onkeydown={(e) => e.key === 'Escape' && (open = false)}
		placeholder="Search"
		aria-label="Search Items"
		class="w-full min-w-0 rounded bg-zinc-800 px-3 py-1.5 text-sm text-white placeholder:text-zinc-500"
	/>
	<select bind:value={choice} aria-label="Search scope" class="rounded bg-zinc-800 px-2 py-1.5 text-sm text-zinc-300">
		<option value="everywhere">Everywhere</option>
		<option value="library">Library</option>
		{#if pageScope.scope === 'collection'}<option value="collection">Collection</option>{/if}
	</select>
	<select bind:value={type} aria-label="Media type" class="rounded bg-zinc-800 px-2 py-1.5 text-sm text-zinc-300">
		<option value="">All</option>
		<option value="movie">Movies</option>
		<option value="series">Series</option>
		<option value="game">Games</option>
	</select>
	{#if open && q.trim() && results}
		<ul class="absolute top-full right-0 left-0 z-10 mt-1 max-h-96 overflow-y-auto rounded border border-zinc-700 bg-zinc-900 shadow-lg">
			{#each results as item (item.id)}
				<li>
					<a href="/items/{item.id}" onclick={close} class="flex items-center gap-3 px-3 py-2 text-sm hover:bg-zinc-800 focus:bg-zinc-800">
						{#if item.cover}<img src={item.cover} alt="" class="h-12 w-8 rounded object-cover" />{:else}<span class="h-12 w-8 rounded bg-zinc-800"></span>{/if}
						<span class="flex-1 text-white">{item.name}</span>
						<span class="text-zinc-400">{item.mediaType}{item.primaryReleaseDate ? ' · ' + item.primaryReleaseDate.split('-')[0] : ''}</span>
					</a>
				</li>
			{:else}
				<li class="px-3 py-2 text-sm text-zinc-400">No Items found</li>
			{/each}
			{#if scope.scope === 'everywhere' && everywhere.isFetching}<li class="px-3 py-2 text-sm text-zinc-500">Searching providers…</li>{/if}
			{#if everywhere.error ?? local.error}<li role="alert" class="px-3 py-2 text-sm text-red-400">{(everywhere.error ?? local.error)?.message}</li>{/if}
		</ul>
	{/if}
</search>
