<script lang="ts">
	import type { DateStatus } from '#lib/item.ts';
	import Badge from './Badge.svelte';
	import type { IconName } from './icons.ts';

	let { status }: { status: DateStatus } = $props();

	const look: Record<DateStatus, { name: IconName; label: string; tone: string }> = {
		confirmed: { name: 'check', label: 'Confirmed', tone: 'bg-action/14 text-action' },
		delayed: { name: 'delayed', label: 'Delayed', tone: 'bg-delayed/15 text-delayed' },
		estimated: { name: 'clock', label: 'Estimated', tone: 'bg-white/8 text-soft' },
		unannounced: { name: 'unknown', label: 'Not announced', tone: 'bg-white/6 text-muted' }
	};
</script>

<Badge {...look[status]} />
