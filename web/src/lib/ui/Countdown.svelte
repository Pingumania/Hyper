<script lang="ts">
	import type { DatePrecision } from '#lib/api/types.ts';
	import { countdown, formatDate, releaseStatus } from '#lib/dates.ts';
	import Icon from './Icon.svelte';

	/** Solid accent within 14 days, neutral later, muted with ? while unknown. `overlay` darkens the neutral chip over a cover. */
	let {
		date,
		precision,
		today,
		hero = false,
		overlay = false
	}: { date: string; precision: DatePrecision; today: string; hero?: boolean; overlay?: boolean } = $props();

	const c = $derived(countdown(date, precision, today));
	const full = $derived([releaseStatus(date, precision, today), formatDate(date, precision)].filter(Boolean).join(', '));
	const icon = $derived(c.tone === 'unknown' ? 'unknown' : c.tone === 'out' ? 'check' : 'hourglass');
	const chip = $derived(
		c.tone === 'soon' ? 'bg-action text-on-accent' : overlay ? 'bg-on-accent/80 text-ink' : c.tone === 'later' ? 'bg-raised text-ink' : 'bg-raised text-muted'
	);
</script>

{#if hero}
	<span
		role="img"
		aria-label={full}
		title={full}
		class="inline-flex items-center gap-3 rounded-full py-2.5 pr-5 pl-3 {c.tone === 'soon' ? 'bg-action/14 text-action' : 'bg-white/8 text-ink'}"
	>
		<span class="flex size-10 items-center justify-center rounded-full {c.tone === 'soon' ? 'bg-action text-on-accent' : 'bg-raised text-soft'}">
			<Icon name={icon} stroke={2.2} />
		</span>
		<span class="font-display text-3xl leading-none font-bold">{c.label}</span>
		{#if c.tone === 'soon'}<span class="text-sm text-soft">{formatDate(date, precision)}</span>{/if}
	</span>
{:else}
	<span role="img" aria-label={full} title={full} class="inline-flex items-center gap-1.5 rounded-full py-1 pr-2.5 pl-1.5 text-[13px] font-semibold {chip}">
		<Icon name={icon} size={14} stroke={2.2} />{c.label}
	</span>
{/if}
