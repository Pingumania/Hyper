<script lang="ts" generics="V extends string">
	import type { Snippet } from 'svelte';
	import { Select } from 'bits-ui';
	import { ui } from '#lib/style.ts';
	import Icon from './Icon.svelte';

	/** Dropdown. `value` stays what the caller passes; leave it out for a menu of actions, with `placeholder` as its text. */
	let {
		value,
		options,
		onchange,
		label,
		placeholder = '',
		disabled = false,
		class: cls = ui.select,
		children
	}: {
		value?: V;
		options: { value: V; label: string }[];
		onchange: (value: V) => void;
		label: string;
		placeholder?: string;
		disabled?: boolean;
		class?: string;
		/** Replaces the text and chevron of the closed dropdown. */
		children?: Snippet;
	} = $props();

	const shown = $derived(options.find((o) => o.value === value)?.label ?? placeholder);
</script>

<Select.Root type="single" items={options} disabled={disabled || options.length === 0} allowDeselect={false} bind:value={() => value ?? '', (v) => onchange(v as V)}>
	<Select.Trigger aria-label={shown === placeholder ? label : `${label}: ${shown}`} title={label} class="inline-flex items-center gap-2 disabled:opacity-50 {cls}">
		{#if children}
			{@render children()}
		{:else}
			<span class="min-w-0 flex-1 truncate text-left">{shown}</span>
			<span class="text-muted"><Icon name="next" size={16} stroke={2.2} class="rotate-90" /></span>
		{/if}
	</Select.Trigger>
	<Select.Portal>
		<Select.Content align="start" sideOffset={6} collisionPadding={8} class="z-40 flex max-h-80 min-w-(--bits-select-anchor-width) flex-col rounded-row border border-line bg-surface p-1.5 text-sm text-ink">
			<Select.Viewport>
				{#each options as o (o.value)}
					<Select.Item
						value={o.value}
						label={o.label}
						class="flex cursor-pointer items-center justify-between gap-3 rounded-tag px-3 py-2 outline-none data-highlighted:bg-raised"
					>
						{o.label}
						{#if value !== undefined}<span class="text-action {o.value === value ? '' : 'invisible'}"><Icon name="check" size={16} stroke={2.4} /></span>{/if}
					</Select.Item>
				{/each}
			</Select.Viewport>
		</Select.Content>
	</Select.Portal>
</Select.Root>
