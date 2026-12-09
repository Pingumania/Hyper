<script lang="ts">
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import ItemList from '#lib/ItemList.svelte';
	import { collectionKey, collectionsQuery } from '#lib/library.ts';

	const id = $derived(Number(page.params.id));
	const collections = createQuery(() => collectionsQuery(api));
	const name = $derived(collections.data?.items.find((c) => c.id === id)?.name);
</script>

<a href="/collections" class="text-sm text-zinc-400 hover:text-white">← Collections</a>
<h1 class="mt-1 mb-4 text-2xl font-semibold">{name ?? 'Collection'}</h1>

{#key id}
	<ItemList queryKey={collectionKey(id)} path="/api/collections/{id}/items" collectionId={id} empty="This Collection is empty. Add Items from your Library." />
{/key}
