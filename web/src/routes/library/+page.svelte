<script lang="ts">
	import { page } from '$app/state';
	import ItemList from '#lib/ItemList.svelte';
	import { libraryKey } from '#lib/library.ts';
	import { ui } from '#lib/style.ts';

	const list = $derived(page.url.searchParams.get('list') === 'released' ? 'released' : 'upcoming');
	const views = [
		{ list: 'upcoming', label: 'Upcoming' },
		{ list: 'released', label: 'Released' }
	];
</script>

<h1 class="mb-5 {ui.h1}">Library</h1>

<nav class="mb-6 {ui.segmented}" aria-label="Library views">
	{#each views as v (v.list)}
		<a
			href="/library?list={v.list}"
			aria-current={list === v.list ? 'page' : undefined}
			class={ui.segment}>{v.label}</a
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
