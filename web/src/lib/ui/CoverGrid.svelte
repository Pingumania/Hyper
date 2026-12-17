<script lang="ts" generics="T extends { id: number }">
	import type { Snippet } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { coverGap, coverLayout } from '#lib/covers.ts';

	/** Sizes the covers and limits their number to fill whole rows; target is about how many to show. */
	let { items, target, children }: { items: T[]; target?: number; children: Snippet<[T]> } = $props();

	let width = $state(0);
	const layout = $derived(coverLayout(width, items.length, { target }));
	const shown = $derived(items.slice(0, layout.shown));

	// Mounting a long list's cards all at once blocks the page, so each mounts when it first comes near the screen.
	const near = new SvelteSet<number>();
	const mountWhenNear = (id: number) => (el: Element) => {
		const observer = new IntersectionObserver(
			(entries) => {
				if (!entries.some((e) => e.isIntersecting)) return;
				near.add(id);
				observer.disconnect();
			},
			{ rootMargin: '600px' }
		);
		observer.observe(el);
		return () => observer.disconnect();
	};
</script>

<ul bind:clientWidth={width} class="grid gap-y-5" style:grid-template-columns="repeat({layout.cols}, minmax(0, 1fr))" style:column-gap="{coverGap}px">
	{#each shown as item (item.id)}
		<li class="flex min-w-0 flex-col gap-2.5">
			{#if near.has(item.id)}
				{@render children(item)}
			{:else}
				<!-- As tall as an ItemCard: the cover and 45 px under it. -->
				<div class="pb-[45px]" {@attach mountWhenNear(item.id)}><div class="aspect-[2/3]"></div></div>
			{/if}
		</li>
	{/each}
</ul>
