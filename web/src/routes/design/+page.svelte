<script lang="ts">
	import appCss from '../../app.css?raw';
	import type { DatePrecision, MediaType } from '#lib/api/types.ts';
	import AddTitle from '#lib/AddTitle.svelte';
	import BlurImage from '#lib/BlurImage.svelte';
	import { mediaLabel, ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Countdown from '#lib/ui/Countdown.svelte';
	import Cover from '#lib/ui/Cover.svelte';
	import CoverGrid from '#lib/ui/CoverGrid.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import MediaBadge from '#lib/ui/MediaBadge.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Thumb from '#lib/ui/Thumb.svelte';
	import { icons, type IconName } from '#lib/ui/icons.ts';

	// Read from app.css, so every token shows up here by itself.
	const tokens = (kind: string) => [...appCss.matchAll(new RegExp(`--${kind}-([\\w-]+):\\s*([^;]+);`, 'g'))].map(([, name, value]) => ({ name, value }));

	const today = '2030-01-10';
	const blurhash = 'LEHV6nWB2yk8pyo0adR*.7kCMdnj';
	// An image that never loads, so the BlurHash placeholder stays visible.
	const noImage = 'data:,';
	const dates: { date: string; precision: DatePrecision }[] = [
		{ date: '2030-01-10', precision: 'day' },
		{ date: '2030-01-15', precision: 'day' },
		{ date: '2030-06-01', precision: 'month' },
		{ date: '2030-07-01', precision: 'quarter' },
		{ date: '2031-01-01', precision: 'year' },
		{ date: '', precision: 'tba' },
		{ date: '2029-12-01', precision: 'day' }
	];
	const covers = (Object.keys(mediaLabel) as MediaType[]).map((mediaType, i) => ({
		id: i,
		mediaType,
		cover: i ? '' : noImage,
		coverBlurhash: blurhash,
		primaryReleaseDate: dates[i + 1].date,
		primaryReleasePrecision: dates[i + 1].precision
	}));
	let segment = $state('One');
</script>

{#snippet group(title: string)}
	<h2 class="mt-10 mb-4 {ui.h2}">{title}</h2>
{/snippet}

<h1 class={ui.h1}>Design</h1>
<p class="mt-1.5 {ui.muted}">Every element, drawn with the app's own code.</p>

{@render group('Colours')}
<ul class="grid grid-cols-[repeat(auto-fill,minmax(130px,1fr))] gap-4">
	{#each tokens('color') as c (c.name)}
		<li class="flex flex-col gap-1.5 text-sm">
			<span class="h-16 rounded-row border border-line" style:background={c.value}></span>
			{c.name}
			<code class="text-xs text-muted">{c.value}</code>
		</li>
	{/each}
</ul>

{@render group('Corners')}
<ul class="flex flex-wrap gap-4">
	{#each tokens('radius') as r (r.name)}
		<li class="flex flex-col gap-1.5 text-sm">
			<span class="h-20 w-28 bg-raised" style:border-radius={r.value}></span>
			{r.name}
			<code class="text-xs text-muted">{r.value}</code>
		</li>
	{/each}
</ul>

{@render group('Text')}
<div class="flex flex-col gap-3">
	<span class="font-display text-[56px] leading-none font-bold">Hero title</span>
	<span class={ui.h1}>Page title</span>
	<span class={ui.h2}>Section title</span>
	<p>Body text</p>
	<p class="text-soft">Soft text</p>
	<p class={ui.muted}>Muted text</p>
	<p class={ui.ok}>Success text</p>
	<a href="/design" class="text-action hover:underline">Link</a>
</div>

{@render group('Icons')}
<ul class="grid grid-cols-[repeat(auto-fill,minmax(100px,1fr))] gap-4">
	{#each Object.keys(icons) as IconName[] as name (name)}
		<li class="flex flex-col items-center gap-2 text-xs text-muted"><span class="text-ink"><Icon {name} size={28} /></span>{name}</li>
	{/each}
</ul>

{@render group('Badges')}
<div class="flex flex-wrap items-center gap-3">
	{#each covers as c (c.mediaType)}<MediaBadge type={c.mediaType} />{/each}
	<StatusBadge status="confirmed" />
	<StatusBadge status="delayed" />
	<StatusBadge status="estimated" />
	<StatusBadge status="unannounced" />
	<Badge name="removed" label="Removed" tone={ui.error} />
	<Badge name="check" label="Tracked" tone="bg-action text-on-accent" />
	<span class="{ui.tag} bg-raised">Tag</span>
</div>

{@render group('Countdowns')}
<div class="flex flex-wrap items-center gap-3">
	{#each dates as d (d.date)}<Countdown {...d} {today} />{/each}
</div>
<div class="mt-4 flex flex-wrap items-center gap-3">
	{#each dates as d (d.date)}<Countdown {...d} {today} hero />{/each}
</div>

{@render group('Covers')}
<CoverGrid items={covers}>
	{#snippet children(item)}<Cover {item} {today} />{/snippet}
</CoverGrid>
<ul class="mt-7 grid grid-cols-[repeat(auto-fill,minmax(150px,170px))] gap-5">
	<li>
		<Cover item={covers[0]} {today}>
			<span class="absolute top-2.5 right-2.5"><Badge name="removed" label="Removed" tone="bg-on-accent/80 text-error" /></span>
		</Cover>
	</li>
	<li>
		<Cover item={covers[0]} {today}>
			<span class="absolute top-2.5 right-2.5"><IconButton name="plus" label="Track" size={36} tone="bg-on-accent/80 text-ink hover:bg-on-accent" /></span>
		</Cover>
	</li>
	<li><BlurImage src={noImage} {blurhash} class="aspect-video rounded-cover" /></li>
</ul>

{@render group('Buttons')}
<div class="flex flex-wrap items-center gap-3">
	<button class={ui.primary}>Primary</button>
	<button class={ui.primary} disabled>Disabled</button>
	<button class={ui.quiet}><Icon name="plus" size={16} />Quiet</button>
	<button class={ui.quiet} disabled>Disabled</button>
	<IconButton name="check" label="Off" />
	<IconButton name="check" label="On" solid />
	<IconButton name="trash" label="Small" size={36} />
	<IconButton name="trash" label="Disabled" disabled />
	<AddTitle />
</div>

{@render group('Inputs')}
<div class="flex flex-wrap items-center gap-3">
	<input class={ui.field} placeholder="Field" aria-label="Field" />
	<input class={ui.field} value="Read-only" aria-label="Read-only field" readonly />
	<Select class={ui.select} label="Select" value={segment} onchange={(v) => (segment = v)} options={['One', 'Two', 'Three'].map((s) => ({ value: s, label: s }))} />
	<div role="group" aria-label="Segments" class={ui.segmented}>
		{#each ['One', 'Two', 'Three'] as s (s)}
			<button aria-pressed={segment === s} onclick={() => (segment = s)} class={ui.segment}>{s}</button>
		{/each}
	</div>
</div>

{@render group('Surfaces and messages')}
<div class="flex flex-col gap-3">
	<div class={ui.panel}>Panel</div>
	<div class="flex items-center gap-3.5 px-3 py-2.5 {ui.row}"><Thumb src="" /><MediaBadge type="movie" /><span class="flex-1 font-medium">Row</span></div>
	<Alert>Error message</Alert>
</div>
