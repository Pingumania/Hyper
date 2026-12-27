<script lang="ts" generics="L extends string">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import type { MediaType } from '#lib/api/types.ts';
	import { mediaPlural, mediaText, mediaTypes, ui } from '#lib/style.ts';
	import Icon from '#lib/ui/Icon.svelte';

	/** Title, search field and filters of a page that lists Items. The filters are links that keep the choice in ?list= and ?type=. */
	let {
		title,
		q = $bindable(),
		placeholder,
		lists,
		list,
		type,
		all,
		children
	}: {
		title: string;
		q: string;
		placeholder: string;
		lists: Record<L, string>;
		list: L;
		type: MediaType | '';
		/** Offers All besides the Media types. */
		all: boolean;
		/** Buttons beside the search field. */
		children?: Snippet;
	} = $props();

	const href = (l: L, t: MediaType | '') => `${page.url.pathname}?list=${l}&type=${t}`;
	const types = $derived<(MediaType | '')[]>(all ? ['', ...mediaTypes] : mediaTypes);
</script>

<header class="mb-5 flex flex-wrap items-center justify-between gap-4">
	<h1 class={ui.h1}>{title}</h1>
	<search class="flex flex-1 flex-wrap items-center gap-3">
		<label class="flex h-11 min-w-56 flex-1 items-center gap-2.5 rounded-row border border-line bg-surface px-3.5 text-muted focus-within:border-action">
			<Icon name="search" size={18} />
			<input type="search" bind:value={q} aria-label={placeholder} placeholder="{placeholder}…" class="min-w-0 flex-1 bg-transparent text-sm text-ink outline-none placeholder:text-muted" />
		</label>
		{@render children?.()}
	</search>
</header>

<div class="mb-6 flex flex-wrap gap-3">
	{#if !q.trim()}
		<nav class={ui.segmented} aria-label="{title} lists">
			{#each Object.entries<string>(lists) as [l, label] (l)}
				<a href={href(l as L, type)} aria-current={list === l ? 'page' : undefined} class={ui.segment}>{label}</a>
			{/each}
		</nav>
	{/if}
	<nav class={ui.segmented} aria-label="Media type">
		{#each types as t (t)}
			<a href={href(list, t)} aria-current={type === t ? 'page' : undefined} class="{ui.segment} gap-2">
				{#if t}<span class={mediaText[t]}><Icon name={t} size={20} /></span>{mediaPlural[t]}{:else}All{/if}
			</a>
		{/each}
	</nav>
</div>
