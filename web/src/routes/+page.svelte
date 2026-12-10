<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { meQuery } from '#lib/api/index.ts';
	import { ui } from '#lib/style.ts';

	const me = createQuery(() => meQuery);
</script>

<header class="flex flex-col gap-1.5">
	<h1 class={ui.h1}>Welcome, {me.data?.username}</h1>
	<p class="text-[15px] text-muted">Track the release dates of movies, series and games.</p>
</header>
