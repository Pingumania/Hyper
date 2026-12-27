<script lang="ts">
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';
	import Icon from './Icon.svelte';
	import type { IconName } from './icons.ts';

	/** Icon button: neutral when off, solid accent when on or primary. With `href` it renders a link. */
	let {
		name,
		label,
		solid = false,
		size = 48,
		href,
		tone = 'bg-white/12 text-ink hover:bg-white/20',
		class: cls = '',
		...rest
	}: { name: IconName; label: string; solid?: boolean; size?: number; href?: string; tone?: string; class?: string } & HTMLButtonAttributes &
		HTMLAnchorAttributes = $props();
	// Even, so it centres on whole pixels in an even-sized button.
	const iconSize = $derived(2 * Math.round(size * 0.35));
	const classes = $derived(
		`inline-flex shrink-0 items-center justify-center rounded-icon transition-[color,background-color,scale] disabled:opacity-50 motion-safe:enabled:active:scale-86 ${solid ? 'bg-action text-on-accent hover:bg-action/90' : tone} ${cls}`
	);
</script>

{#if href}
	<a {href} aria-label={label} title={label} class={classes} style:width="{size}px" style:height="{size}px" {...rest}>
		<Icon {name} size={iconSize} stroke={1.8} />
	</a>
{:else}
	<button type="button" aria-label={label} title={label} class={classes} style:width="{size}px" style:height="{size}px" {...rest}>
		<Icon {name} size={iconSize} stroke={1.8} />
	</button>
{/if}
