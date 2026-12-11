<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ItemSummary } from '#lib/api/types.ts';
	import BlurImage from '#lib/BlurImage.svelte';
	import Countdown from './Countdown.svelte';
	import MediaBadge from './MediaBadge.svelte';

	/** An Item's cover with its media type and countdown; children overlay it, such as a badge in the free top right corner. */
	let {
		item,
		today,
		children
	}: {
		item: Pick<ItemSummary, 'cover' | 'coverBlurhash' | 'mediaType' | 'primaryReleaseDate' | 'primaryReleasePrecision'>;
		today: string;
		children?: Snippet;
	} = $props();
</script>

<span class="relative block aspect-[2/3] overflow-hidden rounded-cover bg-raised">
	{#if item.cover}<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="h-full w-full" />{/if}
	<span class="absolute top-2.5 left-2.5 flex rounded-icon bg-on-accent/90"><MediaBadge type={item.mediaType} size={36} /></span>
	<span class="absolute bottom-2.5 left-2.5">
		<Countdown date={item.primaryReleaseDate} precision={item.primaryReleasePrecision} {today} overlay />
	</span>
	{@render children?.()}
</span>
