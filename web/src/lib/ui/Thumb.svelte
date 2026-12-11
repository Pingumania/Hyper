<script lang="ts">
	/** A small cover for list rows. */
	let { src }: { src: string } = $props();
</script>

{#if src}
	<img {src} alt="" class="h-12 w-8 rounded-tag object-cover" loading="lazy" />
{:else}
	<span class="h-12 w-8 rounded-tag bg-raised"></span>
{/if}
