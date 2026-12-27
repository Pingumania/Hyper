<script lang="ts">
	import Icon from './Icon.svelte';
	import type { IconName } from './icons.ts';

	/** A tinted icon such as a media type or date status; the word lives in its tooltip and aria-label. */
	let {
		name,
		label,
		tone = 'bg-white/8 text-soft',
		size = 32
	}: { name: IconName; label: string; tone?: string; size?: number } = $props();
</script>

<span
	role="img"
	aria-label={label}
	title={label}
	class="inline-flex shrink-0 items-center justify-center rounded-icon {tone}"
	style:width="{size}px"
	style:height="{size}px"
>
	<Icon {name} size={2 * Math.round(size * 0.35)} />
</span>
