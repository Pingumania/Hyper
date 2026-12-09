<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { meQuery } from '#lib/api/index.ts';

	const me = createQuery(() => meQuery);
</script>

<h1 class="text-2xl font-semibold">Welcome, {me.data?.username}</h1>
<p class="mt-2 text-zinc-400">Track the release dates of movies, series and games.</p>
