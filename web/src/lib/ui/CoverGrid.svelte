<script lang="ts" generics="T extends { id: number }">
	import type { Snippet } from 'svelte';
	import { coverGap, coverLayout } from '#lib/covers.ts';

	/** Sizes the covers and limits their number to fill whole rows; target is about how many to show. */
	let { items, target, children }: { items: T[]; target?: number; children: Snippet<[T]> } = $props();

	let width = $state(0);
	const layout = $derived(coverLayout(width, items.length, { target }));
	const shown = $derived(items.slice(0, layout.shown));
</script>

<ul bind:clientWidth={width} class="grid gap-y-7" style:grid-template-columns="repeat({layout.cols}, minmax(0, 1fr))" style:column-gap="{coverGap}px">
	{#each shown as item (item.id)}
		<li class="flex min-w-0 flex-col gap-2.5">{@render children(item)}</li>
	{/each}
</ul>
