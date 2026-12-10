<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	/** An error message: red tint with the error icon. */
	let { children, class: cls = '' }: { children: Snippet; class?: string } = $props();
</script>

<p role="alert" class="flex items-center gap-2.5 rounded-row bg-error/15 px-4 py-2.5 text-sm text-error {cls}">
	<Icon name="error" size={18} />
	<span class="min-w-0">{@render children()}</span>
</p>
