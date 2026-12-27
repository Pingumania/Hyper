<script lang="ts">
	import type { DatePrecision } from '#lib/api/types.ts';
	import { countdown, formatDate, releaseStatus } from '#lib/dates.ts';
	import Icon from './Icon.svelte';

	/** Solid accent within 14 days, neutral later, muted with ? while unknown. */
	let {
		date,
		precision,
		today,
		hero = false
	}: { date: string; precision: DatePrecision; today: string; hero?: boolean } = $props();

	const c = $derived(countdown(date, precision, today));
	const full = $derived([releaseStatus(date, precision, today), formatDate(date, precision)].filter(Boolean).join(', '));
	const icon = $derived(c.tone === 'unknown' ? 'unknown' : c.tone === 'out' ? 'check' : 'hourglass');
	const chip = $derived(
		c.tone === 'soon' ? 'bg-action text-on-accent' : c.tone === 'later' ? 'bg-raised text-ink' : 'bg-raised text-muted'
	);
</script>

{#if hero}
	<span
		role="img"
		aria-label={full}
		title={full}
		class="inline-flex h-12 items-center gap-2.5 rounded-row pr-4 pl-1.5 {c.tone === 'soon' ? 'bg-action/14 text-action' : 'bg-white/8 text-ink'}"
	>
		<span class="flex size-9 items-center justify-center rounded-icon {c.tone === 'soon' ? 'bg-action text-on-accent' : 'bg-raised text-soft'}">
			<Icon name={icon} size={26} stroke={1.9} />
		</span>
		<span class="font-display text-2xl leading-none font-bold">{c.label}</span>
	</span>
{:else}
	<span role="img" aria-label={full} title={full} class="inline-flex items-center gap-1.5 rounded-tag py-1 pr-2.5 pl-1.5 text-[13px] font-semibold {chip}">
		<Icon name={icon} size={14} stroke={1.9} />{c.label}
	</span>
{/if}
