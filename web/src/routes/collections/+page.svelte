<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { Collection } from '#lib/api/types.ts';
	import { collectionsKey, collectionsQuery } from '#lib/library.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';

	const client = useQueryClient();
	const collections = createQuery(() => collectionsQuery(api));

	let name = $state('');
	let editing = $state<number>();
	let newName = $state('');

	const done = () => client.invalidateQueries({ queryKey: collectionsKey });
	const create = createMutation(() => ({
		mutationFn: (n: string) => api.send<Collection>('POST', '/api/collections', { name: n }),
		onSuccess: () => {
			name = '';
			return done();
		}
	}));
	const rename = createMutation(() => ({
		mutationFn: (c: Collection) => api.send<Collection>('PATCH', `/api/collections/${c.id}`, { name: c.name }),
		onSuccess: () => {
			editing = undefined;
			return done();
		}
	}));
	const remove = createMutation(() => ({
		mutationFn: (c: Collection) => api.send('DELETE', `/api/collections/${c.id}`),
		onSuccess: (_: unknown, c: Collection) => {
			client.removeQueries({ queryKey: ['collection', c.id] });
			return done();
		}
	}));
	const error = $derived(create.error ?? rename.error ?? remove.error);

	function submit(event: SubmitEvent) {
		event.preventDefault();
		create.mutate(name);
	}

	function submitRename(event: SubmitEvent, c: Collection) {
		event.preventDefault();
		rename.mutate({ id: c.id, name: newName });
	}

	function startRename(c: Collection) {
		editing = c.id;
		newName = c.name;
	}

	function confirmDelete(c: Collection) {
		if (confirm(`Delete the Collection ${c.name}? Its Items stay in your Library.`)) remove.mutate(c);
	}
</script>

<div class="mx-auto 2xl:w-3/4">
	<h1 class="mb-5 {ui.h1}">Collections</h1>

	<form onsubmit={submit} class="mb-6 flex gap-2">
		<input bind:value={name} required maxlength="100" placeholder="New Collection name" aria-label="New Collection name" class="min-w-0 flex-1 {ui.field}" />
		<button disabled={create.isPending} class={ui.primary}><Icon name="plus" size={18} stroke={2.2} />Create</button>
	</form>

	{#if error}
		<Alert class="mb-3">{error.message}</Alert>
	{/if}

	{#if collections.error}
		<Alert>Could not load your Collections: {collections.error.message}</Alert>
	{:else if collections.data && collections.data.items.length === 0}
		<p class={ui.muted}>No Collections yet. Create one to group Items from your Library.</p>
	{:else if collections.data}
		<ul class="grid grid-cols-1 gap-2 lg:grid-cols-2">
			{#each collections.data.items as c (c.id)}
				<li class="flex min-h-14 items-center gap-3 px-3 {ui.row}">
					{#if editing === c.id}
						<form onsubmit={(e) => submitRename(e, c)} class="flex flex-1 items-center gap-2 py-1.5">
							<!-- svelte-ignore a11y_autofocus -->
							<input bind:value={newName} required maxlength="100" autofocus aria-label="Collection name" class="min-w-0 flex-1 {ui.field}" />
							<button disabled={rename.isPending} class={ui.primary}>Save</button>
							<button type="button" onclick={() => (editing = undefined)} class={ui.quiet}>Cancel</button>
						</form>
					{:else}
						<span class="flex size-9 items-center justify-center rounded-icon bg-raised text-soft"><Icon name="collection" size={18} /></span>
						<a href="/collections/{c.id}" class="flex-1 truncate font-medium text-ink hover:underline">{c.name}</a>
						<IconButton name="edit" label="Rename {c.name}" size={40} onclick={() => startRename(c)} />
						<IconButton name="trash" label="Delete {c.name}" size={40} onclick={() => confirmDelete(c)} />
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</div>
