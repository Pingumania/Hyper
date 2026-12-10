<script lang="ts">
	import type { MediaType } from '#lib/api/types.ts';
	import { mediaLabel, mediaTone } from '#lib/style.ts';
	import Badge from './Badge.svelte';

	let { type, size = 32 }: { type: MediaType; size?: number } = $props();
</script>

<Badge name={type} label={mediaLabel[type]} tone={mediaTone(type)} {size} />
