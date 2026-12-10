<script lang="ts">
	import { icons, type IconName } from './icons.ts';

	/** With a label the icon is an image with that name and tooltip; without one it is decoration next to text. */
	let { name, label, size = 20, stroke = 1.9, class: cls = '' }: { name: IconName; label?: string; size?: number; stroke?: number; class?: string } = $props();
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill="currentColor"
	fill-opacity="0.28"
	stroke="currentColor"
	stroke-width={stroke}
	stroke-linecap="round"
	stroke-linejoin="round"
	class="shrink-0 {cls}"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
>
	{#if label}<title>{label}</title>{/if}
	{@html icons[name]}
</svg>
