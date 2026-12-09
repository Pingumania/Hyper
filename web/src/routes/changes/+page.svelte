<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { ChangeGroup } from '#lib/api/types.ts';
	import { byDay, releaseLabel } from '#lib/changes.ts';
	import { formatDate } from '#lib/dates.ts';

	const changes = createQuery(() => ({ queryKey: ['changes'], queryFn: () => api.get<ChangeGroup[]>('/api/changes') }));
	const days = $derived(byDay(changes.data ?? []));
</script>

<h1 class="mb-1 text-2xl font-semibold">Changes</h1>
<p class="mb-6 text-sm text-zinc-400">Date changes in your Library over the last 30 days, newest first.</p>

{#if changes.error}
	<p role="alert" class="text-sm text-red-400">{changes.error.message}</p>
{:else if changes.data && days.length === 0}
	<p class="text-zinc-400">No changes in the last 30 days.</p>
{/if}

{#each days as d (d.day)}
	<section class="mb-6">
		<h2 class="mb-2 text-sm font-semibold text-zinc-400">{d.day}</h2>
		<ul class="flex flex-col gap-2">
			{#each d.groups as g (g.itemId)}
				<li>
					<details class="rounded border border-zinc-800 bg-zinc-900">
						<summary class="flex cursor-pointer items-center gap-3 px-3 py-2">
							{#if g.cover}
								<img src={g.cover} alt="" class="h-12 w-8 rounded object-cover" loading="lazy" />
							{/if}
							<span class="font-medium">{g.name}</span>
							{#if g.removed}
								<span class="rounded bg-red-900/60 px-2 py-0.5 text-xs text-red-200">Removed</span>
							{/if}
							<span class="ml-auto text-sm text-zinc-400">
								{g.changes.length} {g.changes.length === 1 ? 'change' : 'changes'}
							</span>
						</summary>
						<div class="border-t border-zinc-800 px-3 py-2 text-sm">
							{#if g.removed}
								<p class="text-zinc-400">The provider no longer has this Item; it will be purged after a grace period.</p>
							{/if}
							<ul class="flex flex-col gap-1">
								{#each g.changes as c, i (i)}
									<li class="flex gap-2">
										<span class="w-40 shrink-0 text-zinc-400">{releaseLabel(c)}</span>
										<span class="text-zinc-500 line-through">{formatDate(c.oldDate, c.oldPrecision)}</span>
										<span aria-hidden="true">→</span>
										<span class="sr-only">to</span>
										<span class={c.newPrecision === '' ? 'text-amber-400' : ''}>{formatDate(c.newDate, c.newPrecision)}</span>
									</li>
								{/each}
							</ul>
							<a href={'/items/' + g.itemId} class="mt-2 inline-block text-sky-400 hover:underline">Open {g.name}</a>
						</div>
					</details>
				</li>
			{/each}
		</ul>
	</section>
{/each}
