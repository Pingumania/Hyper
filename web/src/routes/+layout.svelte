<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { queryClient } from '#lib/api/index.ts';
	import Shell from '#lib/Shell.svelte';

	let { children } = $props();
</script>

<QueryClientProvider client={queryClient}>
	{#if page.url.pathname === '/login'}
		{@render children()}
	{:else}
		<Shell>{@render children()}</Shell>
	{/if}
</QueryClientProvider>
