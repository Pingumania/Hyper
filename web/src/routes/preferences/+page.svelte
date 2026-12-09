<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Me } from '#lib/api/types.ts';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const zones = Intl.supportedValuesOf('timeZone');

	let region = $state('');
	let language = $state('');
	let timeZone = $state('');
	$effect.pre(() => {
		if (me.data) ({ region, language, timeZone } = me.data);
	});

	const save = createMutation(() => ({
		mutationFn: (p: Partial<Pick<Me, 'region' | 'language' | 'timeZone'>>) => api.send<Me>('PATCH', '/api/me', p),
		onSuccess: (m: Me) => client.setQueryData(meQuery.queryKey, m)
	}));

	function submit(event: SubmitEvent) {
		event.preventDefault();
		// An empty Time zone means the instance one; the API only accepts an IANA name.
		save.mutate(timeZone ? { region, language, timeZone } : { region, language });
	}
</script>

<h1 class="mb-6 text-2xl font-semibold">Preferences</h1>

<form onsubmit={submit} class="flex max-w-md flex-col gap-4">
	<label class="flex flex-col gap-1 text-sm">
		Region
		<span class="text-zinc-400">Two-letter country code; movie Releases in this country are shown.</span>
		<input bind:value={region} required pattern={'[A-Z]{2}'} maxlength="2" class="rounded border border-zinc-700 bg-zinc-900 px-3 py-2 uppercase" oninput={() => (region = region.toUpperCase())} />
	</label>
	<label class="flex flex-col gap-1 text-sm">
		Language
		<span class="text-zinc-400">Language code like en or pt-BR for names and summaries.</span>
		<input bind:value={language} required pattern={'[a-z]{2}(-[A-Z]{2})?'} class="rounded border border-zinc-700 bg-zinc-900 px-3 py-2" />
	</label>
	<label class="flex flex-col gap-1 text-sm">
		Time zone
		<span class="text-zinc-400">Decides what "today" is and the Local day of episodes.</span>
		<select bind:value={timeZone} class="rounded border border-zinc-700 bg-zinc-900 px-3 py-2">
			{#if !timeZone}
				<option value="">Instance default</option>
			{/if}
			{#if timeZone && !zones.includes(timeZone)}
				<option value={timeZone}>{timeZone}</option>
			{/if}
			{#each zones as zone (zone)}
				<option value={zone}>{zone}</option>
			{/each}
		</select>
	</label>
	{#if save.error}
		<p role="alert" class="text-sm text-red-400">{save.error.message}</p>
	{:else if save.isSuccess}
		<p role="status" class="text-sm text-emerald-400">Saved.</p>
	{/if}
	<button disabled={save.isPending} class="self-start rounded bg-sky-600 px-4 py-2 font-medium text-white hover:bg-sky-500 disabled:opacity-50">Save</button>
</form>
