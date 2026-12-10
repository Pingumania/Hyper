<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { Change, ChangeGroup } from '#lib/api/types.ts';
	import { byDay, releaseLabel } from '#lib/changes.ts';
	import { formatDate } from '#lib/dates.ts';
	import { dateStatus } from '#lib/item.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	const changes = createQuery(() => ({ queryKey: ['changes'], queryFn: () => api.get<ChangeGroup[]>('/api/changes') }));
	const days = $derived(byDay(changes.data ?? []));
	const status = (c: Change) => dateStatus({ date: c.newDate, precision: c.newPrecision || 'tba', history: [c] });
</script>

<h1 class="mb-1.5 {ui.h1}">Changes</h1>
<p class="mb-8 text-[15px] text-muted">Date changes in your Library over the last 30 days, newest first.</p>

{#if changes.error}
	<Alert>{changes.error.message}</Alert>
{:else if changes.data && days.length === 0}
	<p class={ui.muted}>No changes in the last 30 days.</p>
{/if}

{#each days as d (d.day)}
	<section class="mb-8 max-w-3xl">
		<h2 class="mb-3 border-b border-raised pb-2 text-xs font-semibold tracking-[0.08em] text-muted uppercase">{formatDate(d.day, 'day')}</h2>
		<ul class="flex flex-col gap-1.5">
			{#each d.groups as g (g.itemId)}
				<li>
					<details class={ui.row}>
						<summary class="flex cursor-pointer items-center gap-3.5 px-3 py-2.5">
							{#if g.cover}
								<img src={g.cover} alt="" class="h-12 w-8 rounded-tag object-cover" loading="lazy" />
							{:else}
								<span class="h-12 w-8 rounded-tag bg-raised"></span>
							{/if}
							<MediaBadge type={g.mediaType} />
							<span class="min-w-0 flex-1 truncate font-medium">{g.name}</span>
							{#if g.removed}
								<Badge name="removed" label="Removed" tone={ui.error} />
							{/if}
							<span class="text-sm text-muted">
								{g.changes.length} {g.changes.length === 1 ? 'change' : 'changes'}
							</span>
						</summary>
						<div class="border-t border-line px-4 py-3 text-sm">
							{#if g.removed}
								<p class="mb-2 text-muted">The provider no longer has this Item; it will be purged after a grace period.</p>
							{/if}
							<ul class="flex flex-col gap-2">
								{#each g.changes as c, i (i)}
									<li class="flex flex-wrap items-center gap-3">
										<span class="w-40 shrink-0 text-soft">{releaseLabel(c)}</span>
										<span class="text-muted line-through">{formatDate(c.oldDate, c.oldPrecision)}</span>
										<span aria-hidden="true" class="text-muted"><Icon name="next" size={14} /></span>
										<span class="sr-only">to</span>
										<span class="tabular-nums {c.newPrecision === '' ? 'text-error' : 'text-ink'}">{formatDate(c.newDate, c.newPrecision)}</span>
										<StatusBadge status={status(c)} />
									</li>
								{/each}
							</ul>
							<a href={'/items/' + g.itemId} class="mt-3 inline-flex items-center gap-1 text-action hover:underline">Open {g.name}<Icon name="next" size={14} /></a>
						</div>
					</details>
				</li>
			{/each}
		</ul>
	</section>
{/each}
