<script lang="ts" generics="T">
	import type { Snippet } from 'svelte';
	import { ui } from '#lib/style.ts';

	/** Grid of cells at least `min` px wide that shows `rows` rows, with a button to show the rest. */
	let { items, min, gap, rows = 2, label, children }: { items: T[]; min: number; gap: number; rows?: number; label: string; children: Snippet<[T]> } = $props();

	let width = $state(0);
	let open = $state(false);
	const cols = $derived(Math.max(1, Math.floor((width + gap) / (min + gap))));
	const shown = $derived(open ? items : items.slice(0, rows * cols));
</script>

<ul bind:clientWidth={width} class="grid" style:grid-template-columns="repeat({cols}, minmax(0, 1fr))" style:gap="{gap}px">
	{#each shown as item, i (i)}
		<li class="min-w-0">{@render children(item)}</li>
	{/each}
</ul>
{#if items.length > rows * cols}
	<button type="button" onclick={() => (open = !open)} class="{ui.quiet} mt-4">{open ? 'Show fewer' : `Show all ${items.length} ${label}`}</button>
{/if}
