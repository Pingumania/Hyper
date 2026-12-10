<script lang="ts">
	import Icon from './Icon.svelte';
	import type { IconName } from './icons.ts';

	/** A round tinted icon such as a media type or date status; the word lives in its tooltip and aria-label. */
	let {
		name,
		label,
		tone = 'bg-white/8 text-soft',
		size = 32,
		square = false
	}: { name: IconName; label: string; tone?: string; size?: number; square?: boolean } = $props();
</script>

<span
	role="img"
	aria-label={label}
	title={label}
	class="inline-flex shrink-0 items-center justify-center {square ? 'rounded-row' : 'rounded-full'} {tone}"
	style:width="{size}px"
	style:height="{size}px"
>
	<Icon {name} size={Math.round(size / 2)} />
</span>
