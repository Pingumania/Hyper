<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import { headingFont, headingFonts, setHeadingFont } from '#lib/font.ts';
	import type { Me } from '#lib/api/types.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Select from '#lib/ui/Select.svelte';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const zones = Intl.supportedValuesOf('timeZone');
	let font = $state(headingFont());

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

	const zoneOptions = $derived((timeZone && !zones.includes(timeZone) ? [timeZone, ...zones] : zones).map((z) => ({ value: z, label: z })));

	function submit(event: SubmitEvent) {
		event.preventDefault();
		// An empty Time zone means the instance one; the API only accepts an IANA name.
		save.mutate(timeZone ? { region, language, timeZone } : { region, language });
	}
</script>

<h1 class="mb-6 {ui.h1}">Preferences</h1>

<form onsubmit={submit} class="flex flex-col gap-5 {ui.panel}">
	<div class="grid grid-cols-[repeat(auto-fit,minmax(min(280px,100%),1fr))] items-end gap-5">
		<label class="flex flex-col gap-1 text-sm">
			Region
			<span class="text-muted">Two-letter country code; movie Releases in this country are shown.</span>
			<input bind:value={region} required pattern={'[A-Z]{2}'} maxlength="2" class="{ui.field} uppercase" oninput={() => (region = region.toUpperCase())} />
		</label>
		<label class="flex flex-col gap-1 text-sm">
			Language
			<span class="text-muted">Language code like en or pt-BR for names and summaries.</span>
			<input bind:value={language} required pattern={'[a-z]{2}(-[A-Z]{2})?'} class={ui.field} />
		</label>
		<!-- Firefox opens its quick find on "/", which every time zone name contains. -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div class="flex flex-col gap-1 text-sm" onkeydown={(e) => e.key === '/' && e.preventDefault()}>
			Time zone
			<span class="text-muted">Decides what "today" is and the Local day of episodes.</span>
			<Select value={timeZone} onchange={(v) => (timeZone = v)} label="Time zone" placeholder="Instance default" options={zoneOptions} class="{ui.select} w-full!" />
		</div>
	</div>
	{#if save.error}
		<Alert>{save.error.message}</Alert>
	{:else if save.isSuccess}
		<p role="status" class={ui.ok}>Saved.</p>
	{/if}
	<button disabled={save.isPending} class="self-start {ui.primary}">Save</button>
</form>

<section class="mt-6 flex flex-col gap-1 text-sm {ui.panel}">
	Heading font
	<span class="text-muted">Used for titles and numbers; kept in this browser.</span>
	<Select value={font} onchange={(v) => setHeadingFont((font = v))} label="Heading font" options={headingFonts} class="{ui.select} w-56" />
</section>
