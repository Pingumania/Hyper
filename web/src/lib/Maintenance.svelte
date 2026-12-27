<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from './api/index.ts';
	import type { Maintenance } from './api/types.ts';
	import { ui } from './style.ts';
	import Alert from './ui/Alert.svelte';
	import Badge from './ui/Badge.svelte';
	import Icon from './ui/Icon.svelte';
	import type { IconName } from './ui/icons.ts';

	/** The saved image cache cap in MB. */
	let { capMB }: { capMB: string } = $props();

	const client = useQueryClient();
	const key = ['maintenance'];
	const busy = (m?: Maintenance) => !!m && (m.libraryDue > 0 || m.discoverDue || m.leftoversDue);
	const status = createQuery(() => ({
		queryKey: key,
		queryFn: () => api.get<Maintenance>('/api/maintenance'),
		refetchInterval: (q) => (busy(q.state.data) ? 2000 : false)
	}));
	const run = createMutation(() => ({
		mutationFn: (action: string) => api.send<Maintenance>('POST', `/api/maintenance/${action}`),
		onSuccess: (m) => client.setQueryData(key, m)
	}));

	const rows = $derived.by(() => {
		const m = status.data;
		if (!m) return [];
		const n = (v: number) => v.toLocaleString();
		const items = (v: number) => `${n(v)} ${v === 1 ? 'Item' : 'Items'}`;
		const synced = m.syncedAt ? `last synced ${new Date(m.syncedAt * 1000).toLocaleString()}` : 'not synced yet';
		return [
			{
				action: 'sync-library',
				icon: 'library',
				tone: 'bg-tracked/18 text-tracked',
				title: 'Library',
				text: m.libraryDue ? `Syncing, ${n(m.libraryDue)} of ${items(m.tracked)} left` : `${items(m.tracked)}, ${synced}`
			},
			{
				action: 'sync-discover',
				icon: 'discover',
				tone: 'bg-action/18 text-action',
				title: 'Discover lists',
				text: m.discoverDue ? 'Syncing…' : 'Refresh by themselves every 6 hours'
			},
			{
				action: 'clear-images',
				icon: 'image',
				title: 'Image cache',
				text: `${n(Math.round(m.imageBytes / 2 ** 20))} of ${capMB} MB used`,
				confirm: 'Clear the image cache? Images download again when someone views them.'
			},
			{
				action: 'clear-leftovers',
				icon: 'search',
				title: 'Untracked Items',
				text: m.leftoversDue ? `Clearing, ${n(m.leftovers)} left` : `${n(m.leftovers)} left over from search`,
				confirm: 'Clear the untracked Items left over from search? Items in a Library or in Discover, and those related to them, stay.'
			}
		] satisfies { action: string; icon: IconName; tone?: string; title: string; text: string; confirm?: string }[];
	});
</script>

<section class={ui.panel}>
	<h3 class="mb-2 font-display text-lg font-semibold">Maintenance</h3>
	{#if run.error ?? status.error}
		<Alert class="mb-2">{(run.error ?? status.error)?.message}</Alert>
	{/if}
	{#each rows as r (r.action)}
		<div class="flex items-center gap-3.5 border-t border-line py-3 first-of-type:border-t-0">
			<span aria-hidden="true" class="flex"><Badge name={r.icon} label={r.title} tone={r.tone} size={40} /></span>
			<div class="min-w-0 flex-1">
				<div class="text-[15px] font-medium">{r.title}</div>
				<div class={ui.muted}>{r.text}</div>
			</div>
			<button
				type="button"
				disabled={run.isPending}
				aria-label="{r.confirm ? 'Clear' : 'Sync'} {r.title}"
				onclick={() => (!r.confirm || confirm(r.confirm)) && run.mutate(r.action)}
				class="w-32 shrink-0 {ui.quiet}"
			>
				<Icon name={r.confirm ? 'trash' : 'sync'} stroke={1.8} />{r.confirm ? 'Clear' : 'Sync now'}
			</button>
		</div>
	{/each}
</section>
