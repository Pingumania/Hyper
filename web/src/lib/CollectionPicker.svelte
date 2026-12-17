<script lang="ts">
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { fade } from 'svelte/transition';
	import { api } from '#lib/api/index.ts';
	import type { Collection } from '#lib/api/types.ts';
	import { itemQuery } from '#lib/item.ts';
	import { collectionsKey, collectionsQuery, libraryActions } from '#lib/library.ts';
	import Icon from '#lib/ui/Icon.svelte';

	/** Lists the user's Collections over an Item's cover, or where `class` places it; each row adds the Item to its Collection or takes it out. */
	let {
		id,
		name: itemName,
		onfail,
		onclose,
		class: cls = 'absolute inset-x-0 top-0 flex aspect-[2/3] flex-col justify-end p-1.5'
	}: { id: number; name: string; onfail: (message: string) => void; onclose: () => void; class?: string } = $props();

	const client = useQueryClient();
	const actions = libraryActions(client, api);
	const collections = createQuery(() => collectionsQuery(api));
	const detail = createQuery(() => itemQuery(api, id));
	const holds = $derived(new Set(detail.data?.collections ?? []));

	let naming = $state(false);
	let name = $state('');
	let busy = $state(false);
	let error = $state('');

	async function toggle(cid: number) {
		const inside = holds.has(cid);
		const key = itemQuery(api, id).queryKey;
		client.setQueryData(key, (d) => d && { ...d, collections: inside ? d.collections.filter((c) => c !== cid) : [...d.collections, cid] });
		onfail('');
		try {
			await (inside ? actions.removeFromCollection(cid, id) : actions.addToCollection(cid, id));
		} catch (err) {
			onfail(err instanceof Error ? err.message : String(err));
		} finally {
			client.invalidateQueries({ queryKey: key });
		}
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			const c = await api.send<Collection>('POST', '/api/collections', { name: name.trim() });
			await client.invalidateQueries({ queryKey: collectionsKey });
			[naming, name] = [false, ''];
			await toggle(c.id);
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}

	const row = 'flex w-full items-center gap-2 rounded-tag px-3 py-2 text-left hover:bg-raised';
</script>

<!-- Covers the whole cover, so a click above the panel closes it instead of opening the Item. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div transition:fade={{ duration: 120 }} onclick={(e) => e.target === e.currentTarget && onclose()} class={cls}>
	<div {@attach (el) => el.querySelector<HTMLElement>('button, input')?.focus()} role="group" aria-label="Collections of {itemName}" class="max-h-full overflow-y-auto rounded-row border border-line bg-surface p-1.5 text-sm text-ink shadow-lg shadow-black/50">
		{#if collections.data?.items.length === 0}
			<p class="px-3 py-2 text-xs text-muted">No Collections yet</p>
		{/if}
		{#each collections.data?.items ?? [] as c (c.id)}
			<button type="button" aria-pressed={holds.has(c.id)} onclick={() => toggle(c.id)} class={row}>
				<span class="min-w-0 flex-1 truncate">{c.name}</span>
				<span class="text-collection {holds.has(c.id) ? '' : 'invisible'}"><Icon name="check" size={16} stroke={2.4} /></span>
			</button>
		{/each}
		{#if naming}
			<form onsubmit={create} class="flex gap-1 p-1">
				<input bind:value={name} {@attach (el) => el.focus()} required aria-label="Name of the new Collection" placeholder="Name" class="h-8 min-w-0 flex-1 rounded-tag border border-line bg-surface px-2.5 text-[13px] text-ink outline-none placeholder:text-muted focus:border-action" />
				<button disabled={busy} class="h-8 rounded-tag bg-action px-3 text-xs font-semibold text-on-accent hover:bg-action/90 disabled:opacity-50">Add</button>
			</form>
			{#if error}<p class="px-2 pb-1 text-xs text-error">{error}</p>{/if}
		{:else}
			<button type="button" onclick={() => (naming = true)} class="{row} text-action"><Icon name="plus" size={16} stroke={2.2} />New Collection…</button>
		{/if}
	</div>
</div>
