<script lang="ts">
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { ItemSummary } from '#lib/api/types.ts';
	import BlurImage from '#lib/BlurImage.svelte';
	import { countdown, formatDate, releaseStatus } from '#lib/dates.ts';
	import { itemHref } from '#lib/item.ts';
	import { collectionsQuery, libraryActions } from '#lib/library.ts';
	import { mediaLabel, mediaText } from '#lib/style.ts';
	import TrackButton from '#lib/TrackButton.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Select from '#lib/ui/Select.svelte';

	/** An Item as a cover with its title, countdown and actions below. ItemList calculates this card's height. */
	let {
		item,
		today,
		collectionId,
		onfail,
		prefetch
	}: {
		item: ItemSummary;
		today: string;
		/** Set on a Collection page to offer removing the Item from it. */
		collectionId?: number;
		onfail: (message: string) => void;
		prefetch?: () => void;
	} = $props();

	const actions = libraryActions(useQueryClient(), api);
	const collections = createQuery(() => collectionsQuery(api));

	const left = $derived(countdown(item.primaryReleaseDate, item.primaryReleasePrecision, today));
	const full = $derived(
		[releaseStatus(item.primaryReleaseDate, item.primaryReleasePrecision, today), formatDate(item.primaryReleaseDate, item.primaryReleasePrecision)]
			.filter(Boolean)
			.join(', ')
	);
	const options = $derived([
		...(collections.data?.items ?? []).filter((c) => c.id !== collectionId).map((c) => ({ value: String(c.id), label: c.name })),
		...(collectionId ? [{ value: 'remove', label: 'Remove from this Collection' }] : [])
	]);

	// Stays set after the first hover or focus, so the frame can fade out.
	let lit = $state(false);

	async function collect(value: string) {
		const fail = onfail;
		fail('');
		try {
			await (value === 'remove' && collectionId ? actions.removeFromCollection(collectionId, item.id) : actions.addToCollection(Number(value), item.id));
		} catch (err) {
			fail(err instanceof Error ? err.message : String(err));
		}
	}
</script>

<article class="group relative" onpointerenter={() => (lit = true)} onfocusin={() => (lit = true)}>
	{#if item.cover && lit}
		<!-- Mouseover highlight: a frame in the colours of the cover. It appears at once and fades out, so fast mouse moves show it too. -->
		<div class="pointer-events-none absolute -inset-[5px] overflow-hidden rounded-[17px] opacity-0 transition-opacity duration-300 will-change-[opacity] group-hover:opacity-100 group-hover:duration-0 group-has-[a:focus-visible]:opacity-100">
			<img src="{item.cover}/blur" alt="" class="h-full w-full scale-140 object-cover brightness-130 saturate-160" />
		</div>
	{/if}
	<!-- A real border, not an overlay, so a bright cover cannot leak past its antialiased outer edge. -->
	<div class="relative rounded-cover border border-edge">
		<!-- clip-path cuts each layer at the curve, so no dark layer sits under a cover: it would show at the corners. -->
		<div class="@container relative [clip-path:inset(0_round_calc(var(--radius-cover)-1px))] {item.cover ? '' : 'bg-card'}">
			<a href={itemHref(item.id)} onmouseenter={prefetch} onfocus={prefetch} class="block focus-visible:-outline-offset-2">
				<span class="block aspect-[2/3] {item.cover ? '' : 'bg-raised'}">
					{#if item.cover}<BlurImage src={item.cover} blurhash={item.coverBlurhash} alt="" class="h-full w-full" />{/if}
				</span>
				{#if item.cover}
					<!-- The cover mirrored and blurred behind the footer, starting 28 px above it. -->
					<span class="pointer-events-none absolute inset-x-0 bottom-0 h-23 overflow-hidden [mask-image:linear-gradient(transparent,#000_28px)]">
						<img src="{item.cover}/blur" alt="" loading="lazy" class="absolute inset-x-0 top-2.5 aspect-[2/3] w-full scale-x-115 -scale-y-115 object-cover" />
						<!-- Caps the brightness, so the title stays readable on a white cover. -->
						<span class="absolute inset-0 bg-[#aaa] mix-blend-darken"></span>
						<span class="absolute inset-0 bg-linear-to-b from-transparent to-card/40 to-30%"></span>
						<!-- Sets a floor on the brightness, so the buttons stay visible on a dark cover. -->
						<span class="absolute inset-0 bg-[#34373e] mix-blend-lighten"></span>
					</span>
				{/if}
				<!-- Padding, taken back by negative margins, keeps truncate from cutting off the text shadow. -->
				<span class="relative -mt-1 -mb-2 block truncate px-1.5 py-2 text-center font-display text-[15px] leading-5 font-semibold text-shadow-[0_0_3px_#000,0_0_6px_#000e,0_1px_10px_#000b]" title={item.name}>{item.name}</span>
			</a>
			<div class="relative flex h-10 items-center gap-1 py-1 px-1">
				<span class="mr-auto flex h-8 min-w-0 items-center gap-1.5 rounded-control border border-black bg-button pr-3.5 pl-2 text-[13px] font-semibold @max-[200px]:gap-1 @max-[200px]:pr-2.5 @max-[200px]:pl-1.5 @max-[200px]:text-xs @max-[180px]:px-1.5">
					<span class="flex @max-[180px]:hidden {mediaText[item.mediaType]}"><Icon name={item.mediaType} size={18} label={mediaLabel[item.mediaType]} /></span>
					{#if item.removed}
						<span class="truncate text-error">Removed</span>
					{:else}
						<span role="img" aria-label={full} title={full} class="truncate {left.tone === 'soon' ? 'text-action' : 'text-ink'}">{left.label}</span>
					{/if}
				</span>
				<Select label="Add {item.name} to a Collection" {options} onchange={collect} class="size-8 shrink-0 justify-center rounded-icon border border-black bg-button text-collection hover:bg-button-tint">
					<Icon name="collectionAdd" size={20} stroke={2.1} />
				</Select>
				<TrackButton {item} {onfail} />
			</div>
		</div>
	</div>
</article>
