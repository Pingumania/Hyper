<script lang="ts">
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import ItemList from '#lib/ItemList.svelte';
	import { collectionKey, collectionsQuery } from '#lib/library.ts';
	import { ui } from '#lib/style.ts';
	import Icon from '#lib/ui/Icon.svelte';

	const id = $derived(Number(page.params.id));
	const collections = createQuery(() => collectionsQuery(api));
	const name = $derived(collections.data?.items.find((c) => c.id === id)?.name);
</script>

<a href="/collections" class="inline-flex items-center gap-1 text-sm text-muted hover:text-ink"><Icon name="prev" size={16} />Collections</a>
<h1 class="mt-2 mb-5 {ui.h1}">{name ?? 'Collection'}</h1>

{#key id}
	<ItemList queryKey={collectionKey(id)} path="/api/collections/{id}/items" collectionId={id} empty="This Collection is empty. Add Items from your Library." />
{/key}
