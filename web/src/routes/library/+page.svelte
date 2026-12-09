<script lang="ts">
	import { page } from '$app/state';
	import ItemList from '#lib/ItemList.svelte';
	import { libraryKey } from '#lib/library.ts';

	const list = $derived(page.url.searchParams.get('list') === 'released' ? 'released' : 'upcoming');
	const views = [
		{ list: 'upcoming', label: 'Upcoming' },
		{ list: 'released', label: 'Released' }
	];
</script>

<h1 class="mb-4 text-2xl font-semibold">Library</h1>

<nav class="mb-4 flex gap-1" aria-label="Library views">
	{#each views as v (v.list)}
		<a
			href="/library?list={v.list}"
			aria-current={list === v.list ? 'page' : undefined}
			class="rounded px-3 py-1.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white aria-[current=page]:bg-zinc-800 aria-[current=page]:text-white">{v.label}</a
		>
	{/each}
</nav>

{#key list}
	<ItemList
		queryKey={libraryKey(list)}
		path="/api/library?list={list}"
		empty={list === 'upcoming' ? 'Nothing upcoming in your Library. Track an Item to see it here.' : 'No Released Items in your Library yet.'}
	/>
{/key}
