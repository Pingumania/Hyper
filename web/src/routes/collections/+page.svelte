<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { Collection } from '#lib/api/types.ts';
	import { collectionsKey, collectionsQuery } from '#lib/library.ts';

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

<h1 class="mb-4 text-2xl font-semibold">Collections</h1>

<form onsubmit={submit} class="mb-6 flex max-w-md gap-2">
	<input bind:value={name} required maxlength="100" placeholder="New Collection name" aria-label="New Collection name" class="flex-1 rounded border border-zinc-700 bg-zinc-900 px-3 py-2" />
	<button disabled={create.isPending} class="rounded bg-sky-600 px-4 py-2 font-medium text-white hover:bg-sky-500 disabled:opacity-50">Create</button>
</form>

{#if error}
	<p role="alert" class="mb-3 text-sm text-red-400">{error.message}</p>
{/if}

{#if collections.error}
	<p role="alert" class="text-red-400">Could not load your Collections: {collections.error.message}</p>
{:else if collections.data && collections.data.items.length === 0}
	<p class="text-zinc-400">No Collections yet. Create one to group Items from your Library.</p>
{:else if collections.data}
	<ul class="max-w-2xl divide-y divide-zinc-800">
		{#each collections.data.items as c (c.id)}
			<li class="flex items-center gap-2 py-2">
				{#if editing === c.id}
					<form onsubmit={(e) => submitRename(e, c)} class="flex flex-1 gap-2">
						<!-- svelte-ignore a11y_autofocus -->
						<input bind:value={newName} required maxlength="100" autofocus aria-label="Collection name" class="flex-1 rounded border border-zinc-700 bg-zinc-900 px-3 py-1.5" />
						<button disabled={rename.isPending} class="rounded bg-sky-600 px-3 py-1.5 text-sm text-white hover:bg-sky-500 disabled:opacity-50">Save</button>
						<button type="button" onclick={() => (editing = undefined)} class="rounded px-3 py-1.5 text-sm text-zinc-300 hover:bg-zinc-800">Cancel</button>
					</form>
				{:else}
					<a href="/collections/{c.id}" class="flex-1 truncate text-white hover:underline">{c.name}</a>
					<button onclick={() => startRename(c)} class="rounded px-3 py-1.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white">Rename</button>
					<button onclick={() => confirmDelete(c)} class="rounded px-3 py-1.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-red-400">Delete</button>
				{/if}
			</li>
		{/each}
	</ul>
{/if}
